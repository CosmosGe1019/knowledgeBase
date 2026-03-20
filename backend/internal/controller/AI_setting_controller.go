package controller

import (
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"rustpbx-backend/internal/dao/AI_setting_dao"
	"rustpbx-backend/internal/model"
	"rustpbx-backend/internal/pkg/request"
	"rustpbx-backend/pkg/log"
)

// CreateAISettingHandler 创建 AI 设定的处理函数
// @Summary 创建 AI 设定
// @Description 创建一个新的 AI 设定
// @Tags AI 设定
// @Accept  json
// @Produce json
// @Param   setting body request.AISettingCreateRequest true "AI 设定信息"
// @Success 200
// @Failure 400 {string} string "参数错误"
// @Failure 500 {string} string "内部错误"
// @Router /api/ai-settings/add [post]
func CreateAISettingHandler(c *gin.Context) {
	var setting model.AISetting
	if err := c.ShouldBindJSON(&setting); err != nil {
		log.Logger.Error("CreateAISettingHandler", zap.Error(err))
		c.JSON(http.StatusBadRequest, "参数错误")
		return
	}
	setting.UserID = c.GetUint("user_id")

	setting.Personality = setting.Personality + "我将和你进行实时对话，你的回答不能超过100个字符。"

	ass := AI_setting_dao.New()
	settingData, err := ass.CreateAISetting(context.Background(), &setting)
	if err != nil {
		log.Logger.Error("CreateAISettingHandler", zap.Error(err))
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	c.JSON(http.StatusOK, settingData.ToModel())
}

// UpdateAISettingHandler 更新 AI 设定的处理函数
// @Summary 更新 AI 设定
// @Description 根据 ID 更新 AI 设定
// @Tags AI 设定
// @Accept  json
// @Produce json
// @Param   setting body request.AISettingUpdateRequest true "AI 设定信息"
// @Success 200
// @Failure 400 {string} string "参数错误"
// @Failure 500 {string} string "内部错误"
// @Router /api/ai-settings/update [put]
func UpdateAISettingHandler(c *gin.Context) {
	var setting model.AISetting
	if err := c.ShouldBindJSON(&setting); err != nil {
		log.Logger.Error("UpdateAISettingHandler", zap.Error(err))
		c.JSON(http.StatusBadRequest, "参数错误")
		return
	}

	ass := AI_setting_dao.New()

	querySetting, err := ass.GetAISettingByUUID(context.Background(), setting.UUID)
	if err != nil {
		log.Logger.Error("UpdateAISettingHandler", zap.Error(err))
		c.JSON(http.StatusNotFound, "设定不存在")
		return
	}

	if querySetting.UserID != c.GetUint("user_id") {
		log.Logger.Error("UpdateAISettingHandler", zap.Error(fmt.Errorf("user id not match")))
		c.JSON(http.StatusForbidden, "用户id不匹配")
		return
	}

	err = ass.UpdateAISettingByUUID(context.Background(), &setting)
	if err != nil {
		log.Logger.Error("UpdateAISettingHandler", zap.Error(err))
		c.JSON(http.StatusInternalServerError, "参数错误")
		return
	}

	c.JSON(http.StatusOK, nil)
}

// DeleteAISettingHandler 删除 AI 设定的处理函数
// @Summary 删除 AI 设定
// @Description 根据 ID 删除 AI 设定
// @Tags AI 设定
// @Accept  json
// @Produce json
// @Param   uuid path uint true "AI 设定 uuid"
// @Success 200
// @Failure 400 {string} string "参数错误"
// @Failure 500 {string} string "内部错误"
// @Router /api/ai-settings/delete/{uuid} [delete]
func DeleteAISettingHandler(c *gin.Context) {
	idStr := c.Param("uuid")
	ass := AI_setting_dao.New()

	querySetting, err := ass.GetAISettingByUUID(context.Background(), idStr)
	if err != nil {
		log.Logger.Error("DeleteAISettingHandler", zap.Error(err))
		c.JSON(http.StatusNotFound, "设定不存在")
		return
	}

	if querySetting.UserID != c.GetUint("user_id") {
		log.Logger.Error("DeleteAISettingHandler", zap.Error(fmt.Errorf("user id not match")))
		c.JSON(http.StatusForbidden, "用户id不匹配")
		return
	}

	err = ass.DeleteAISettingByUUID(context.Background(), idStr)
	if err != nil {
		log.Logger.Error("DeleteAISettingHandler", zap.Error(err))
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	c.JSON(http.StatusOK, nil)
}

// ListAISettingsHandler 获取所有 AI 设定的处理函数
// @Summary 获取所有 AI 设定
// @Description 获取所有 AI 设定列表
// @Tags AI 设定
// @Accept  json
// @Produce json
// @Param   request query request.PageQuery true "分页查询参数"
// @Success 200
// @Failure 400 {string} string "参数错误"
// @Failure 500 {string} string "内部错误"
// @Router /api/ai-settings/list [get]
func ListAISettingsHandler(c *gin.Context) {
	var query request.PageQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		log.Logger.Error("ListAISettingsHandler", zap.Error(err))
		c.JSON(http.StatusBadRequest, "参数错误")
		return
	}

	ass := AI_setting_dao.New()
	settings, err := ass.GetUserAISettings(context.Background(), query.Page, query.PageSize, c.GetUint("user_id"))
	if err != nil {
		log.Logger.Error("ListAISettingsHandler", zap.Error(err))
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	var settingRes []model.AISettingRes

	for _, setting := range settings {
		settingRes = append(settingRes, setting.ToModel())
	}

	c.JSON(http.StatusOK, settingRes)
}

// SingleAISettingHandler 查看单一 AI 设定的处理函数
// @Summary 查看 AI 设定
// @Description 根据 ID 查看 AI 设定
// @Tags AI 设定
// @Accept  json
// @Produce json
// @Param   uuid path uint true "AI 设定 uuid"
// @Success 200
// @Failure 400 {string} string "参数错误"
// @Failure 500 {string} string "内部错误"
// @Router /api/ai-settings/view/{uuid} [get]
func SingleAISettingHandler(c *gin.Context) {
	idStr := c.Param("uuid")

	ass := AI_setting_dao.New()
	setting, err := ass.GetAISettingByUUID(context.Background(), idStr)
	if err != nil {
		log.Logger.Error("SingleAISettingHandler", zap.Error(err))
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	c.JSON(http.StatusOK, setting.ToModel())
}
