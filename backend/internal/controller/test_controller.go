package controller

import "github.com/gin-gonic/gin"

// TestApi 处理测试 API 请求，返回包含 "Hello World" 消息的 JSON 响应。
// @Summary 测试 API
// @Description 返回一个包含 "Hello World" 消息的 JSON 响应
// @Tags 测试
// @Accept  json
// @Produce json
// @Success 200 {object} map[string]string
// @Router /api/test [get]
func TestApi(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "Hello World",
	})
}
