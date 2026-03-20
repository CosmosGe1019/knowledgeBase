package text_dao

import (
	"context"
	"errors"
	"fmt"
	"rustpbx-backend/data"
	"rustpbx-backend/internal/model"
	"strconv"

	"gorm.io/gorm"
)

type TextDAO struct {
	db *gorm.DB
}

var ErrNotFound = errors.New("记录不存在")

func New() *TextDAO {

	return &TextDAO{
		db: data.GetDB(),
	}
}

// 2. 创建命名空间记录
func (s *TextDAO) CreateNameSpace(ctx context.Context, namespace *model.Namespace) (*model.Namespace, error) {
	result := s.db.WithContext(ctx).Create(namespace)
	if result.Error != nil {
		return nil, result.Error
	}
	return namespace, nil
}

// 查询高频文本（联查元数据）

func (s *TextDAO) GetFileChunkByUUID(ctx context.Context, textUUID string) (model.FileChunk, error) {
	var meta model.FileChunk

	// 查询元数据
	if err := s.db.WithContext(ctx).Model(&model.FileChunk{}).Where("uuid = ?", textUUID).First(&meta).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.FileChunk{}, errors.New("文本不存在")
		}
		return model.FileChunk{}, err
	}
	return meta, nil
}

func (s *TextDAO) GetNameSpaceByTextID(ctx context.Context, textID uint) (model.Namespace, error) {
	var meta model.FileChunk
	var namespace model.Namespace

	// 查询元数据
	if err := s.db.WithContext(ctx).Where("id = ?", textID).First(&meta).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Namespace{}, errors.New("文本不存在")
		}
		return model.Namespace{}, err
	}
	if err := s.db.WithContext(ctx).Where("id = ?", meta.NamespaceID).First(&namespace).Error; err != nil {
		return model.Namespace{}, err
	}
	return namespace, nil

}

func (s *TextDAO) GetNameSpacesByUserID(ctx context.Context, UserID uint, page, pageSize int) ([]*model.Namespace, error) {
	var namespaces []*model.Namespace

	result := s.db.WithContext(ctx).
		Where("user_id = ?", UserID).
		Order("updated_at DESC").
		Scopes(Paginator(page, pageSize)).
		Find(&namespaces)

	if result.Error != nil {
		return nil, result.Error
	}

	return namespaces, nil
}

func (s *TextDAO) GetNameSpaceByUUID(ctx context.Context, UUID string) (model.Namespace, error) {

	var namespace model.Namespace

	// 查询原始内容
	if err := s.db.WithContext(ctx).Where("uuid = ?", UUID).First(&namespace).Error; err != nil {
		return model.Namespace{}, fmt.Errorf("查询文本空间失败: %w", err)
	}

	return namespace, nil
}

func (s *TextDAO) GetNameSpaceByID(ctx context.Context, ID uint) (model.Namespace, error) {

	var namespace model.Namespace

	// 查询原始内容
	if err := s.db.WithContext(ctx).Where("id = ?", ID).First(&namespace).Error; err != nil {
		return model.Namespace{}, fmt.Errorf("查询文本空间失败: %w", err)
	}

	return namespace, nil
}

func (s *TextDAO) GetNameSpaceByName(ctx context.Context, name string) (model.Namespace, error) {
	var namespace model.Namespace
	if err := s.db.WithContext(ctx).Where("name = ?", name).First(&namespace).Error; err != nil {
		return model.Namespace{}, fmt.Errorf("查询文本空间失败: %w", err)
	}
	return namespace, nil
}
func Paginator(page, pageSize int) func(db *gorm.DB) *gorm.DB {
	//log.Logger.Info("正在分页")
	return func(db *gorm.DB) *gorm.DB {
		if page < 1 {
			page = 1
		}
		return db.Offset(pageSize * (page - 1)).Limit(pageSize)
	}
}

func (s *TextDAO) GetFileChunkByNamespace(ctx context.Context, namespaceId uint, page, pageSize int) ([]*model.FileChunk, error) {
	var fileChunks []*model.FileChunk
	if result := s.db.WithContext(ctx).
		Where("namespace_id = ?", namespaceId).
		Order("updated_at DESC").
		Scopes(Paginator(page, pageSize)).
		Find(&fileChunks); result.Error != nil {
		return nil, result.Error
	}
	return fileChunks, nil
}

func (s *TextDAO) GetChunkTextsByNamespaceID(ctx context.Context, namespaceId uint, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 8
	}

	var rows []struct {
		Data string `gorm:"column:data"`
	}

	err := s.db.WithContext(ctx).
		Table("chunks").
		Select("chunks.data").
		Joins("JOIN file_chunks ON file_chunks.id = chunks.file_chunk_id").
		Where("file_chunks.namespace_id = ?", namespaceId).
		Order("chunks.id ASC").
		Limit(limit).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	out := make([]string, 0, len(rows))
	for _, r := range rows {
		if r.Data == "" {
			continue
		}
		out = append(out, r.Data)
	}
	return out, nil
}

func (s *TextDAO) GetRecentFilePathsByNamespaceID(ctx context.Context, namespaceId uint, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 2
	}

	var rows []struct {
		Path string `gorm:"column:path"`
	}

	err := s.db.WithContext(ctx).
		Table("file_chunks").
		Select("upload_files.path").
		Joins("JOIN upload_files ON upload_files.id = file_chunks.file_id").
		Where("file_chunks.namespace_id = ?", namespaceId).
		Order("file_chunks.updated_at DESC").
		Limit(limit).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	out := make([]string, 0, len(rows))
	for _, r := range rows {
		if r.Path == "" {
			continue
		}
		out = append(out, r.Path)
	}
	return out, nil
}

// 5. 更新文本元数据（如状态、索引名称等）
func (s *TextDAO) UpdateFileChunkByID(ctx context.Context, meta *model.FileChunk) error {
	// 校验文本是否存在
	var count int64
	textID := meta.ID
	if err := s.db.Model(&model.FileChunk{}).WithContext(ctx).Where("id = ?", textID).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return errors.New("文本不存在")
	}

	// 执行更新
	return s.db.Model(&model.FileChunk{}).
		WithContext(ctx).
		Where("id = ?", textID).
		Updates(meta).Error
}

func (s *TextDAO) UpdateFileChunkByUUID(ctx context.Context, meta *model.FileChunk) error {
	// 校验文本是否存在
	var count int64
	textUUID := meta.UUID
	if err := s.db.Model(&model.FileChunk{}).WithContext(ctx).Where("uuid = ?", textUUID).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return errors.New("文本不存在")
	}

	// 执行更新
	return s.db.Model(&model.FileChunk{}).
		WithContext(ctx).
		Where("uuid = ?", textUUID).
		Updates(meta).Error
}

// 更新命名空间暂时未写？？？？？？？？？？？？？？？？？？？？？？？？？？？？？？？？？？？
// 5. 更新文本元数据（如状态、索引名称等）
func (s *TextDAO) UpdateNameSpaceByID(ctx context.Context, nameSpace *model.Namespace) error {
	// 校验文本是否存在
	var count int64
	if err := s.db.Model(&model.Namespace{}).WithContext(ctx).Where("id = ?", nameSpace.ID).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return errors.New("命名空间不存在")
	}
	// 执行更新
	return s.db.Model(&model.Namespace{}).
		WithContext(ctx).
		Where("id = ?", nameSpace.ID).
		Updates(nameSpace).Error
}

func (s *TextDAO) DeleteNameSpaceByID(ctx context.Context, NamespaceID string) error {
	// 将string类型ID转换为uint（解决类型不匹配问题）
	id, err := strconv.ParseUint(NamespaceID, 10, 64)
	if err != nil {
		return fmt.Errorf("无效的命名空间ID: %w", err)
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		result := tx.WithContext(ctx).Where("id = ?", uint(id)).Delete(&model.Namespace{})
		// 删除原始内容
		if result.Error != nil {
			return fmt.Errorf("删除命名空间失败: %w", result.Error)
		}
		// 验证是否有记录被删除
		if result.RowsAffected == 0 {
			return fmt.Errorf("命名空间不存在: %s", NamespaceID)
		}
		return nil
	})
}
func (s *TextDAO) DeleteNameSpaceByUUID(ctx context.Context, NamespaceUUID string) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		result := tx.WithContext(ctx).Where("uuid = ?", NamespaceUUID).Delete(&model.Namespace{})
		// 删除原始内容
		if result.Error != nil {
			return fmt.Errorf("删除命名空间失败: %w", result.Error)
		}
		// 验证是否有记录被删除
		if result.RowsAffected == 0 {
			return fmt.Errorf("命名空间不存在: %s", NamespaceUUID)
		}
		return nil
	})
}
func (s *TextDAO) CreatePath(ctx context.Context, path *model.UploadFile) (*model.UploadFile, error) {
	err := s.db.WithContext(ctx).Create(path).Error
	if err != nil {
		return nil, err
	}
	return path, nil
}
func (s *TextDAO) DeletePath(ctx context.Context, id uint) error {
	result := s.db.WithContext(ctx).Where("id = ?", id).Delete(&model.UploadFile{})
	if result.Error != nil {
		return fmt.Errorf("删除文件路径失败: %w", result.Error)
	}
	// 验证是否有记录被删除
	if result.RowsAffected == 0 {
		return errors.New("文件路径不存在")
	}
	return nil
}
func (s *TextDAO) GetPathsByUserID(ctx context.Context, userID uint, page, pagesize int) ([]*model.UploadFile, error) {
	var paths []*model.UploadFile
	err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Scopes(Paginator(page, pagesize)).
		Find(&paths).Error
	if err != nil {
		return nil, fmt.Errorf("查找文件路径失败: %w", err)
	}
	return paths, nil
}

func (s *TextDAO) GetPathByID(ctx context.Context, id uint) (*model.UploadFile, error) {

	var path *model.UploadFile
	err := s.db.WithContext(ctx).Where("id=?", id).Find(&path).Error
	if err != nil {
		return nil, fmt.Errorf("查找文件路径失败: %w", err)
	}
	return path, nil
}

func (s *TextDAO) UpdatePathByID(ctx context.Context, path *model.UploadFile) error {
	var count int64

	if err := s.db.Model(&model.UploadFile{}).WithContext(ctx).Where("id=?", path.ID).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return errors.New("文件路径不存在")
	}
	// 执行更新
	return s.db.Model(&model.UploadFile{}).
		WithContext(ctx).
		Where("id = ?", path.ID).
		Updates(path).Error

}
func (s *TextDAO) DeletePathsByUserID(ctx context.Context, userid uint) error {
	err := s.db.WithContext(ctx).Where("user_id = ?", userid).Delete(&model.UploadFile{}).Error
	if err != nil {
		return fmt.Errorf("删除文件路径失败: %w", err)
	}
	return nil
}
func (s *TextDAO) CreateChunks(ctx context.Context, fileChunk *model.FileChunk, chunks []*model.Chunk) ([]*model.Chunk, error) {
	err := s.db.Transaction(func(tx *gorm.DB) error {
		err := tx.WithContext(ctx).Create(fileChunk).Error
		if err != nil {
			return fmt.Errorf("创建文件块失败: %w", err)
		}

		for i := range chunks {
			chunks[i].FileChunkID = fileChunk.ID
		}

		err = tx.WithContext(ctx).Create(chunks).Error
		if err != nil {
			return fmt.Errorf("创建文件块失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return chunks, nil
}

func (s *TextDAO) DeleteChunksByUUID(ctx context.Context, fileChunkUUID string) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		// 查询 FileChunk 记录
		var fileChunk model.FileChunk
		if err := tx.WithContext(ctx).Model(&model.FileChunk{}).Where("uuid = ?", fileChunkUUID).First(&fileChunk).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil // 记录不存在，直接返回
			}
			return fmt.Errorf("查询 FileChunk 失败: %w", err)
		}

		// 删除关联的 Chunk 记录
		if err := tx.WithContext(ctx).Where("file_chunk_id = ?", fileChunk.ID).Delete(&model.Chunk{}).Error; err != nil {
			return fmt.Errorf("删除关联 Chunk 失败: %w", err)
		}

		// 删除 FileChunk 记录
		if err := tx.WithContext(ctx).Where("uuid = ?", fileChunkUUID).Delete(&model.FileChunk{}).Error; err != nil {
			return fmt.Errorf("删除 FileChunk 失败: %w", err)
		}

		return nil
	})
}
