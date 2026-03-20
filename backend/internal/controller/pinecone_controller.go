package controller

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"rustpbx-backend/internal/constant"
	"rustpbx-backend/internal/dao/text_dao"
	"rustpbx-backend/internal/model"
	"rustpbx-backend/internal/pkg/request"
	"rustpbx-backend/internal/pkg/response"
	"rustpbx-backend/internal/service/knowledge_service"
	"rustpbx-backend/pkg/log"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// UploadAndVectorize 上传文件并开始向量化
// @Summary 上传文件并触发向量化处理
// @Description 接收用户上传的文件，保存文件并记录路径，然后触发向量化处理
// @Tags Pinecone
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "需要上传的文件"
// @Param namespace_uuid formData string true "命名空间 UUID，用于标识向量化的命名空间"
// @Success 200 {string} string "文件上传成功，正在向量化..."
// @Failure 400 {string} string "请求参数错误，如未接收到文件、文件大小超过限制、文件类型错误、上传出错等"
// @Failure 500 {string} string "服务器内部错误，如创建用户上传目录失败、创建路径失败等"
// @Router /api/pinecone/file/upload [post]
func UploadAndVectorize(c *gin.Context) {
	// 获取用户的 UUID
	uuid := c.GetString("uuid")
	userId := c.GetUint("user_id")
	if uuid == "" || userId == 0 {
		c.JSON(http.StatusUnauthorized, "未登录，无法上传文件")
		return
	}

	// 获取命名空间uuid
	namespaceUuid := c.PostForm("namespace_uuid")
	if namespaceUuid == "" {
		c.JSON(http.StatusBadRequest, "未选择命名空间")
		return
	}
	textDAO := text_dao.New()
	// 检查命名空间是否存在
	namespace, err := textDAO.GetNameSpaceByUUID(context.Background(), namespaceUuid)
	if err != nil {
		c.JSON(http.StatusBadRequest, "命名空间不存在")
		return
	}

	// 接收上传的文件
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, "未接收到文件")
		return
	}

	// 文件大小限制
	if file.Size > constant.MaxUploadSize {
		c.JSON(http.StatusBadRequest, "文件大小不能超过 20MB")
		return
	}

	// 文件类型限制
	if !isValidFileType(file.Filename) {
		c.JSON(http.StatusBadRequest, "文件类型错误")
		return
	}

	// 创建用户上传目录
	dirPath := filepath.Join(constant.UploadPath, uuid)
	_, err = os.Stat(dirPath)
	if os.IsNotExist(err) {
		err := os.MkdirAll(dirPath, 0755)
		if err != nil {
			c.JSON(http.StatusInternalServerError, "创建用户上传目录失败")
			return
		}
	}

	path := filepath.Join(dirPath, file.Filename)

	// 检查文件是否已存在,如果存在则重命名
	baseName := strings.TrimSuffix(file.Filename, filepath.Ext(file.Filename))
	ext := filepath.Ext(file.Filename)
	for i := 1; i <= 10; i++ {
		_, err = os.Stat(path)
		if os.IsNotExist(err) {
			// 文件不存在，退出循环
			break
		}
		if i == 10 {
			c.JSON(http.StatusInternalServerError, "尝试 10 次重命名仍失败，文件名重复")
			return
		}
		// 重命名文件
		path = filepath.Join(dirPath, fmt.Sprintf("%s_%d%s", baseName, i, ext))
	}

	// 保存上传的文件
	err = c.SaveUploadedFile(file, path)
	if err != nil {
		c.JSON(http.StatusBadRequest, "上传出错")
		return
	}

	uploadFile, err := textDAO.CreatePath(context.Background(), &model.UploadFile{
		Path:   path,
		UserID: userId,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, "创建路径失败")
		return
	}

	log.Logger.Info("上传文件", zap.Any("uploadFile", uploadFile), zap.Any("namespace", namespace.Name))

	c.JSON(http.StatusOK, file.Filename+" 上传成功, 开始向量化...")

	// 触发向量化处理
	knowledgeService := knowledge_service.Get()
	if knowledgeService == nil {
		c.JSON(http.StatusInternalServerError, "向量化服务初始化失败")
		return
	}

	err = knowledgeService.AddChunks(userId, namespace.ID, uploadFile.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, "向量化处理失败")
		return
	}
}

func isValidFileType(filename string) bool {
	// 获取文件扩展名
	fileType := strings.ToLower(filepath.Ext(filename))
	for _, validType := range constant.ValidFileTypes {
		if fileType == validType {
			return true
		}
	}
	return false
}

// ListFilesByNamespace 分页查询 Pinecone 命名空间下的文件
// @Summary 分页查询 Pinecone 命名空间下的文件
// @Description 获取当前用户在指定命名空间下的所有文件
// @Tags Pinecone
// @Accept  json
// @Produce json
// @Param   request query request.PageQuery true "分页查询参数"
// @Param   namespace_uuid query string true "命名空间 UUID"
// @Success 200
// @Failure 400 {string} string "参数错误"
// @Failure 500 {string} string "内部错误"
// @Router /api/pinecone/file/list [post]
func ListFilesByNamespace(c *gin.Context) {
	// 获取用户的 UUID
	userId := c.GetUint("user_id")
	if userId == 0 {
		c.JSON(http.StatusUnauthorized, "未登录，无法列出文件")
		return
	}
	// 获取命名空间uuid
	namespaceUuid := c.Query("namespace_uuid")
	if namespaceUuid == "" {
		c.JSON(http.StatusBadRequest, "未选择命名空间")
		return
	}
	// 检查命名空间是否存在
	textDAO := text_dao.New()
	namespace, err := textDAO.GetNameSpaceByUUID(context.Background(), namespaceUuid)
	if err != nil {
		c.JSON(http.StatusBadRequest, "命名空间不存在")
		return
	}
	// 获取分页参数
	var query request.PageQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, "参数错误: "+err.Error())
		return
	}

	// 获取文件列表
	fileChunks, err := textDAO.GetFileChunkByNamespace(context.Background(), namespace.ID, query.Page, query.PageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, "列出文件失败")
		return
	}

	res := []response.FileResponse{}

	for _, fileChunk := range fileChunks {
		file, err := textDAO.GetPathByID(context.Background(), fileChunk.FileID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, "列出文件失败")
			return
		}

		filename := filepath.Base(file.Path)

		res = append(res, response.FileResponse{
			UUID:       fileChunk.UUID,
			Name:       filename,
			UpdateTime: fileChunk.UpdatedAt.Format("2006-01-02 15:04:05"),
			SliceCount: fileChunk.SliceCount,
		})
	}

	c.JSON(http.StatusOK, res)
}

// DeleteFileByUuid 删除指定文件
// @Summary 删除指定文件
// @Description 根据文件 UUID 删除指定文件
// @Tags Pinecone
// @Accept  json
// @Produce json
// @Param   file_uuid query string true "文件 UUID"
// @Success 200
// @Failure 400 {string} string "参数错误"
// @Failure 500 {string} string "内部错误"
// @Router /api/pinecone/file/delete [delete]
func DeleteFileByUuid(c *gin.Context) {
	// 获取用户的 UUID
	userId := c.GetUint("user_id")
	if userId == 0 {
		c.JSON(http.StatusUnauthorized, "未登录，无法删除文件")
		return
	}
	// 获取文件uuid
	fileUuid := c.Query("file_uuid")
	if fileUuid == "" {
		c.JSON(http.StatusBadRequest, "未选择文件")
		return
	}
	// 检查文件是否存在
	textDAO := text_dao.New()
	fileChunk, err := textDAO.GetFileChunkByUUID(context.Background(), fileUuid)
	if err != nil {
		c.JSON(http.StatusBadRequest, "文件不存在")
		return
	}
	// 检查文件是否属于当前用户
	if fileChunk.UserID != userId {
		c.JSON(http.StatusForbidden, "文件不属于当前用户")
		return
	}
	// 检查文件对应的命名空间是否存在
	namespace, err := textDAO.GetNameSpaceByID(context.Background(), fileChunk.NamespaceID)
	if err != nil {
		c.JSON(http.StatusBadRequest, "命名空间不存在")
		return
	}

	// 删除sqlite数据库中的数据
	err = textDAO.DeleteChunksByUUID(context.Background(), fileUuid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, "删除数据记录失败")
		return
	}

	// 删除向量数据
	// 向量清理失败不应阻塞“删除成功”反馈（避免前端一直转圈/报 500，但实际文件已删）
	if ks := knowledge_service.Get(); ks != nil {
		if err := ks.DeleteByFileId(fileChunk.FileID, namespace.Name); err != nil {
			log.Logger.Warn("删除向量化数据失败（已删除本地记录）", zap.Error(err), zap.Uint("file_id", fileChunk.FileID), zap.String("namespace", namespace.Name))
		}
	}

	c.JSON(http.StatusOK, "删除文件成功")
	return
}

// CreateNamespace 创建 Pinecone 命名空间
// @Summary 创建 Pinecone 命名空间
// @Description 创建一个新的 Pinecone 命名空间
// @Tags Pinecone
// @Accept  json
// @Produce json
// @Param   request body request.CreateNamespaceRequest true "创建命名空间请求"
// @Success 200
// @Failure 400 {string} string "参数错误"
// @Failure 500 {string} string "内部错误"
// @Router /api/pinecone/namespace/create [post]
func CreateNamespace(c *gin.Context) {
	// 获取用户的 UUID
	userId := c.GetUint("user_id")
	if userId == 0 {
		c.JSON(http.StatusUnauthorized, "未登录，无法创建命名空间")
		return
	}

	// 解析请求参数
	var namespaceReq model.Namespace
	if err := c.ShouldBindJSON(&namespaceReq); err != nil {
		c.JSON(http.StatusBadRequest, "参数错误: "+err.Error())
		return
	}

	// 创建命名空间
	textDAO := text_dao.New()
	namespace := &model.Namespace{
		Name:        namespaceReq.Name,
		Description: namespaceReq.Description,
		UserID:      userId,
	}
	namespace, err := textDAO.CreateNameSpace(context.Background(), namespace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, "创建命名空间失败")
		return
	}

	c.JSON(http.StatusOK, "创建命名空间成功")
	log.Logger.Info("创建命名空间成功", zap.Any("namespace_uuid", namespace.UUID), zap.Any("user_id", userId))
	return
}

// UpdateNamespace 更新 Pinecone 命名空间
// @Summary 更新 Pinecone 命名空间
// @Description 根据 UUID 更新一个 Pinecone 命名空间
// @Tags Pinecone
// @Accept  json
// @Produce json
// @Param   request body request.UpdateNamespaceRequest true "更新命名空间请求"
// @Success 200
// @Failure 400 {string} string "参数错误"
// @Failure 500 {string} string "内部错误"
// @Router /api/pinecone/namespace/update [put]
func UpdateNamespace(c *gin.Context) {
	// 获取用户的 UUID
	userId := c.GetUint("user_id")
	if userId == 0 {
		c.JSON(http.StatusUnauthorized, "未登录，无法更新命名空间")
		return
	}

	// 解析请求参数
	var request request.UpdateNamespaceRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, "参数错误")
		return
	}

	// 检查命名空间是否存在
	textDAO := text_dao.New()
	namespace, err := textDAO.GetNameSpaceByUUID(context.Background(), request.UUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, "命名空间不存在")
		return
	}

	// 更新命名空间
	namespace.Description = request.Description
	err = textDAO.UpdateNameSpaceByID(context.Background(), &namespace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, "更新命名空间失败")
		return
	}

	c.JSON(http.StatusOK, "更新命名空间成功")
	log.Logger.Info("更新命名空间成功", zap.Any("namespace_uuid", request.UUID), zap.Any("user_id", userId))
	return
}

// DeleteNamespace 删除 Pinecone 命名空间
// @Summary 删除 Pinecone 命名空间
// @Description 根据 ID 删除一个 Pinecone 命名空间
// @Tags Pinecone
// @Accept  json
// @Produce json
// @Param   uuid path string true "命名空间 UUID"
// @Success 200
// @Failure 400 {string} string "参数错误"
// @Failure 500 {string} string "内部错误"
// @Router /api/pinecone/namespace/delete/{id} [delete]
func DeleteNamespace(c *gin.Context) {
	// 获取用户的 UUID
	userId := c.GetUint("user_id")
	if userId == 0 {
		c.JSON(http.StatusUnauthorized, "未登录，无法删除命名空间")
		return
	}

	// 获取命名空间uuid
	namespaceUuid := c.Param("uuid")
	if namespaceUuid == "" {
		c.JSON(http.StatusBadRequest, "未选择命名空间")
		return
	}

	// 检查命名空间是否存在
	textDAO := text_dao.New()
	namespace, err := textDAO.GetNameSpaceByUUID(context.Background(), namespaceUuid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, "命名空间不存在")
		return
	}

	// 删除命名空间
	if namespace.UserID != uint(userId) {
		c.JSON(http.StatusUnauthorized, "您没有权限删除该命名空间")
		return
	}
	err = textDAO.DeleteNameSpaceByUUID(context.Background(), namespaceUuid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, "删除命名空间失败")
		return
	}

	c.JSON(http.StatusOK, "删除命名空间成功")
	log.Logger.Info("删除命名空间成功", zap.Any("namespace_uuid", namespaceUuid))
	return
}

// ListNamespace 分页查询 Pinecone 命名空间
// @Summary 分页查询 Pinecone 命名空间
// @Description 获取当前用户的所有 Pinecone 命名空间
// @Tags Pinecone
// @Accept  json
// @Produce json
// @Param   request query request.PageQuery true "分页查询参数"
// @Success 200
// @Failure 400 {string} string "参数错误"
// @Failure 500 {string} string "内部错误"
// @Router /api/pinecone/namespace/list [get]
func ListNamespace(c *gin.Context) {
	// 获取用户的 UUID
	userId := c.GetUint("user_id")
	if userId == 0 {
		c.JSON(http.StatusUnauthorized, "未登录，无法获取命名空间列表")
		return
	}

	var query request.PageQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		log.Logger.Error("ListAISettingsHandler", zap.Error(err))
		c.JSON(http.StatusBadRequest, "参数错误")
		return
	}

	// 获取当前用户的所有命名空间
	textDAO := text_dao.New()
	namespaces, err := textDAO.GetNameSpacesByUserID(context.Background(), userId, query.Page, query.PageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, "获取命名空间列表失败")
		return
	}

	c.JSON(http.StatusOK, namespaces)
	log.Logger.Info("获取命名空间列表成功", zap.Int("page", query.Page), zap.Int("page_size", query.PageSize))
	return
}
