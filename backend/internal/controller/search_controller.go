package controller

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"rustpbx-backend/internal/model"
	"rustpbx-backend/pkg/log"
)

// SearchHandler 聚合搜索
// @Summary 聚合搜索
// @Description 模糊匹配
// @Tags 搜索
// @Accept  json
// @Produce  json
// @Param   searchReq body model.SearchRequest false "页码，默认 1"
// @Success 200
// @Failure 400 {string} string "参数错误"
// @Failure 500 {string} string "内部错误"
// @Router /api/search [post]
func SearchHandler(c *gin.Context) {
	var req model.SearchRequest

	err := c.ShouldBindJSON(&req)
	if err != nil {
		log.Logger.Error("SearchHandler", zap.Error(err))
		c.JSON(http.StatusBadRequest, "参数错误")
		return
	}

	log.Logger.Info("SearchHandler", zap.Any("req", req))

	searchMap := map[string]func(*model.SearchRequest) interface{}{
		"user":       searchUser,
		"AI-setting": searchAISetting,
		"message":    searchMessage,
	}

	res := searchMap[req.SearchTypes](&req)
	c.JSON(http.StatusOK, res)
}

func searchUser(req *model.SearchRequest) interface{} {
	return "user"
}

func searchAISetting(req *model.SearchRequest) interface{} {
	return "AiSetting"
}

func searchMessage(req *model.SearchRequest) interface{} {
	return "message"
}
