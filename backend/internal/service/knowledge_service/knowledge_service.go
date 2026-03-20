package knowledge_service

import (
	"context"
	"path/filepath"
	"rustpbx-backend/config"
	"rustpbx-backend/internal/dao/text_dao"
	"rustpbx-backend/internal/model"
	"rustpbx-backend/internal/utils/chunk_util"
	"rustpbx-backend/internal/utils/file_util"
	"rustpbx-backend/pkg/log"
	"strconv"
	"strings"

	"github.com/pinecone-io/go-pinecone/v4/pinecone"
	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/structpb"
)

type PineconeService struct {
	Client *pinecone.Client
	Index  *pinecone.Index
	config *config.PineconeConfig
}

var globalPinecone *PineconeService

func Get() *PineconeService {
	if globalPinecone == nil || globalPinecone.Index == nil {
		Init()
	}

	return globalPinecone
}

func Init() *PineconeService {
	pineconeConfig := config.GetConfig().Pinecone
	client, err := pinecone.NewClient(pinecone.NewClientParams{
		ApiKey: pineconeConfig.ApiKey,
	})
	if err != nil {
		log.Logger.Error("Failed to create Pinecone client", zap.Error(err))
		return nil
	}

	// Initialize the PineconeService with the client and configuration

	globalPinecone = &PineconeService{
		Client: client,
		config: &pineconeConfig,
	}

	// 查询索引是否存在
	index, err := globalPinecone.FindIndexByName(context.Background())
	if err != nil {
		log.Logger.Info("Failed to find index by name", zap.Error(err))
	}
	if index == nil {
		err := globalPinecone.CreateIndex(pineconeConfig.IndexName)
		if err != nil {
			return nil
		}
	}

	globalPinecone.Index = index

	return globalPinecone
}

func (pc *PineconeService) CreateIndex(indexName string) error {
	ctx := context.Background()
	index, err := pc.Client.CreateIndexForModel(ctx, &pinecone.CreateIndexForModelRequest{
		Name:   indexName,
		Cloud:  pinecone.Aws,
		Region: pc.config.IndexRegion,
		Embed: pinecone.CreateIndexForModelEmbed{
			Model:    pc.config.IndexModel,
			FieldMap: map[string]interface{}{"text": "chunk_text"},
		},
	})
	if err != nil {
		log.Logger.Error("Failed to create serverless index: %v", zap.Error(err))
		return err
	}

	log.Logger.Info("Serverless index created successfully", zap.String("index_name", indexName))
	pc.Index = index

	return nil
}

func (pc *PineconeService) FindIndexByName(ctx context.Context) (*pinecone.Index, error) {
	index, err := pc.Client.DescribeIndex(ctx, pc.config.IndexName)
	if err != nil {
		return nil, err
	}

	pc.Index = index

	return index, nil
}

// AddChunks 将文件切片添加到 Pinecone 索引中
// 先将文件内容切片，然后将切片数据存储到数据库中，最后将切片数据上传到 Pinecone 索引
func (pc *PineconeService) AddChunks(userId uint, namespaceId uint, fileId uint) error {
	textDAO := text_dao.New()
	// 获取文件路径
	file, err := textDAO.GetPathByID(context.Background(), fileId)
	if err != nil {
		return err
	}

	// 获取命名空间
	namespace, err := textDAO.GetNameSpaceByID(context.Background(), namespaceId)
	if err != nil {
		return err
	}

	path := file.Path

	content, err := file_util.FileToString(path)
	if err != nil {
		log.Logger.Error("Failed to read file content", zap.Error(err))
		return err
	}

	fileType := strings.ToLower(filepath.Ext(path))
	doc, err := chunk_util.ProcessDocumentContent(content, path, fileType, nil)
	if err != nil {
		log.Logger.Error("Failed to process document content", zap.Error(err))
		return err
	}

	chunks := make([]*model.Chunk, 0, len(doc.Chunks))
	for i := range doc.Chunks {
		chunk := &model.Chunk{
			Data: doc.Chunks[i].Text,
		}
		chunks = append(chunks, chunk)
	}

	fileChunk := &model.FileChunk{
		UserID:      userId,
		NamespaceID: namespaceId,
		FileID:      fileId,
		SliceCount:  len(chunks),
	}

	uploadChunks, err := textDAO.CreateChunks(context.Background(), fileChunk, chunks)
	if err != nil {
		return err
	}

	log.Logger.Info("Adding chunks", zap.Any("chunks", uploadChunks))

	records := make([]*pinecone.IntegratedRecord, 0, len(uploadChunks))
	for _, chunk := range uploadChunks {

		record := &pinecone.IntegratedRecord{
			"_id":        strconv.Itoa(int(chunk.ID)),
			"chunk_text": chunk.Data,
			"file_id":    strconv.Itoa(int(fileId)),
		}
		records = append(records, record)
	}

	idxConn, err := pc.Client.Index(pinecone.NewIndexConnParams{Host: pc.Index.Host, Namespace: namespace.Name})
	if err != nil {
		log.Logger.Error("Failed to create index connection", zap.Error(err))
		return err
	}

	// 批量上传切片数据到 Pinecone 索引
	err = idxConn.UpsertRecords(context.Background(), records)
	if err != nil {
		log.Logger.Error("Failed to upload records to Pinecone", zap.Error(err))
		return err
	}

	log.Logger.Info("Successfully uploaded records to Pinecone", zap.Int("record_count", len(records)))
	return nil
}

func (pc *PineconeService) DeleteByFileId(fileId uint, namespace string) error {
	idxConn, err := pc.Client.Index(pinecone.NewIndexConnParams{Host: pc.Index.Host, Namespace: namespace})
	if err != nil {
		log.Logger.Error("Failed to create index connection", zap.Error(err))
		return err
	}

	metadataFilter := map[string]interface{}{
		"file_id": map[string]interface{}{
			"$eq": strconv.Itoa(int(fileId)),
		},
	}

	filter, err := structpb.NewStruct(metadataFilter)
	if err != nil {
		log.Logger.Error("Failed to create metadata filter", zap.Error(err))
		return err
	}

	err = idxConn.DeleteVectorsByFilter(context.Background(), filter)
	if err != nil {
		log.Logger.Error("Failed to delete vector(s) with filter", zap.Error(err))
		return err
	}

	return nil
}

func (pc *PineconeService) BasicSearch(namespace string, query string) ([]string, error) {
	idxConn, err := pc.Client.Index(pinecone.NewIndexConnParams{Host: pc.Index.Host, Namespace: namespace})
	if err != nil {
		log.Logger.Error("Failed to create index connection", zap.Error(err))
		return nil, err
	}

	topK := pc.config.TopK

	res, err := idxConn.SearchRecords(context.Background(), &pinecone.SearchRecordsRequest{
		Query: pinecone.SearchRecordsQuery{
			TopK: topK,
			Inputs: &map[string]interface{}{
				"text": query,
			},
		},
		Fields: &[]string{"chunk_text"},
	})
	if err != nil {
		log.Logger.Error("Failed to search records", zap.Error(err))
		return nil, err
	}

	log.Logger.Info("Search results", zap.Any("results", res))

	// 过滤低质量数据
	knowledge := pc.dataFilter(res)

	return knowledge, nil
}

func (pc *PineconeService) dataFilter(res *pinecone.SearchRecordsResponse) []string {
	var knowledge []string
	for _, hit := range res.Result.Hits {
		// 过滤低质量数据
		if hit.Score < pc.config.ScoreThreshold {
			continue
		}
		knowledge = append(knowledge, hit.Fields["chunk_text"].(string))
	}
	return knowledge
}
