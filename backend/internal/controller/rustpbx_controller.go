package controller

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"net/url"
	"rustpbx-backend/config"
	"rustpbx-backend/pkg/log"
)

// GetIceUrl 获取 ICE 服务器地址
// @Summary 获取 ICE 服务器地址
// @Description 解析配置中的端点信息，生成 ICE 服务器的访问地址
// @Tags RustPBX
// @Accept  json
// @Produce json
// @Success 200 {object} map[string]string "成功获取 ICE 服务器地址"
// @Failure 500 {string} string "解析 URL 失败"
// @Router /api/rustpbx/ice-url [get]
func GetIceUrl(c *gin.Context) {
	u, err := url.Parse(config.GetConfig().Rustpbx.Endpoint)
	if err != nil {
		log.Logger.Error("Error parsing url", zap.String("url", config.GetConfig().Rustpbx.Endpoint))
		return
	}
	endpointHost := u.Host
	iceUrl := "http://" + endpointHost + "/iceservers"
	log.Logger.Info("ICE URL", zap.String("iceUrl", iceUrl))

	c.JSON(http.StatusOK, gin.H{
		"iceUrl": iceUrl,
	})
}
