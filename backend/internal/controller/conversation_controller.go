package controller

import (
	"context"
	"fmt"
	"net/http"
	"rustpbx-backend/internal/dao/conversation_dao"
	"rustpbx-backend/internal/model"
	"rustpbx-backend/internal/pkg/request"
	"rustpbx-backend/pkg/log"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ListHistoryConversations 列举历史会话
// @Summary 列举所有历史会话
// @Description 根据会话 ID 列举对应的历史消息列表
// @Tags 会话管理
// @Accept  json
// @Produce  json
// @Param   request query request.PageQuery true "分页查询参数"
// @Success 200
// @Failure 400 {string} string "参数错误"
// @Failure 500 {string} string "内部错误"
// @Router /api/conversation/list [get]
func ListHistoryConversations(c *gin.Context) {
	var req request.PageQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		log.Logger.Error("ListHistoryConversations", zap.Error(err))
		c.JSON(http.StatusBadRequest, "参数错误")
		return
	}

	cs := conversation_dao.New()
	conversations, err := cs.GetUserConversations(context.Background(), req.Page, req.PageSize, c.GetUint("user_id"))
	if err != nil {
		log.Logger.Error("ListHistoryConversations", zap.Error(err))
		c.JSON(http.StatusInternalServerError, "参数错误")
		return
	}

	log.Logger.Info("user_id", zap.Uint("user_id", c.GetUint("user_id")))

	var conversationRes []model.ConversationRespond

	for _, conv := range conversations {
		conversationRes = append(conversationRes, conv.ToModel())
	}

	c.JSON(http.StatusOK, conversationRes)
}

// GetMessagesByConversation 获取某个会话下的所有消息
// @Summary 获取某个会话下的所有历史消息
// @Description 根据会话 ID 获取对应的所有历史消息
// @Tags 会话管理
// @Accept  json
// @Produce  json
// @Param   uuid path string true "会话 uuid"
// @Param   request query request.PageQuery true "分页查询参数"
// @Success 200
// @Failure 400 {string} string "参数错误"
// @Failure 500 {string} string "内部错误"
// @Router /api/conversation/messages/list [get]
func GetMessagesByConversation(c *gin.Context) {
	idStr := c.Param("uuid")
	fmt.Println("uuid:", idStr)

	var req request.PageQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		log.Logger.Error("GetMessagesByConversation", zap.Error(err))
		c.JSON(http.StatusBadRequest, "参数错误")
		return
	}

	cs := conversation_dao.New()

	messages, err := cs.GetMessagesByConversationUUID(context.Background(), idStr, req.Page, req.PageSize)
	if err != nil {
		log.Logger.Error("GetMessagesByConversation", zap.Error(err))
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	var messagesRes []model.MessageRespond
	for _, message := range messages {
		messagesRes = append(messagesRes, message.ToModel())
	}

	c.JSON(http.StatusOK, messagesRes)
}

// DeleteConversation 删除会话
// @Summary 删除指定会话
// @Description 根据会话 ID 删除对应的会话
// @Tags 会话管理
// @Accept  json
// @Produce  json
// @Param   uuid path int true "会话 ID"
// @Success 200
// @Failure 400 {string} string "参数错误"
// @Failure 500 {string} string "内部错误"
// @Router /api/conversation/delete/{uuid} [delete]
func DeleteConversation(c *gin.Context) {
	idStr := c.Param("uuid")

	cs := conversation_dao.New()

	Conv, err := cs.GetConversationByUUID(context.Background(), &model.Conversation{
		UUID:   idStr,
		UserID: c.GetUint("user_id"),
	})
	if err != nil {
		log.Logger.Error("DeleteConversation", zap.Error(err))
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	if Conv == nil {
		log.Logger.Error("DeleteConversation", zap.String("uuid", idStr), zap.Error(fmt.Errorf("conversation not found")))
		c.JSON(http.StatusNotFound, "会话不存在")
		return
	}

	err = cs.DeleteConversationByUUID(context.Background(), idStr)
	if err != nil {
		log.Logger.Error("DeleteConversation", zap.Error(err))
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	c.JSON(http.StatusOK, nil)
}

// UpdateConversation 更新会话
// @Summary 更新会话信息
// @Description 更新会话的标题等信息
// @Tags 会话管理
// @Accept  json
// @Produce  json
// @Param   request body model.Conversation true "会话信息"
// @Success 200
// @Failure 400 {string} string "参数错误"
// @Failure 500 {string} string "内部错误"
// @Router /api/conversation/update [put]
func UpdateConversation(c *gin.Context) {
	var conv model.Conversation
	if err := c.ShouldBindJSON(&conv); err != nil {
		log.Logger.Error("UpdateConversation", zap.Error(err))
		c.JSON(http.StatusBadRequest, "参数错误")
		return
	}

	// 确保只能更新属于当前用户的会话
	cs := conversation_dao.New()

	// 这里 GetConversationByUUID 使用 GORM First(&conversation, struct)，它会使用结构体中的非零值字段作为查询条件。
	// 前端传来 UUID 和 Title，所以查询条件会包含这两个。
	// 但我们要根据 UUID 查出记录，不应该带上 Title。
	queryCond := &model.Conversation{
		UUID: conv.UUID,
	}
	existingConv, err := cs.GetConversationByUUID(context.Background(), queryCond)
	if err != nil {
		log.Logger.Error("UpdateConversation GetConversationByUUID", zap.Error(err), zap.Any("query", queryCond))
		// 如果是未找到，GORM 可能会返回 RecordNotFound 错误，或者 dao 处理了返回 nil
		// 暂时认为是内部错误，或者未找到
		c.JSON(http.StatusInternalServerError, "获取会话失败: "+err.Error())
		return
	}
	if existingConv == nil {
		c.JSON(http.StatusNotFound, "会话不存在")
		return
	}

	if existingConv.UserID != c.GetUint("user_id") {
		log.Logger.Warn("UpdateConversation Forbidden", zap.Uint("user_id", c.GetUint("user_id")), zap.Uint("conv_user_id", existingConv.UserID))
		c.JSON(http.StatusForbidden, "无权修改此会话")
		return
	}

	// 创建一个新的结构体用于更新，只包含需要更新的字段
	updateData := &model.Conversation{
		UUID:  conv.UUID,
		Title: conv.Title,
	}

	err = cs.UpdateConversationByUUId(context.Background(), updateData)

	if err != nil {
		log.Logger.Error("UpdateConversation", zap.Error(err))
		c.JSON(http.StatusInternalServerError, "更新失败")
		return
	}

	c.JSON(http.StatusOK, "更新成功")
}
