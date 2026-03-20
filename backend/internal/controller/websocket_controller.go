package controller

import (
	"net/http"
	"rustpbx-backend/internal/ws_server"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upGrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

var FrontConn *ws_server.Client

// RunSocket 运行 WebSocket 连接
// @Summary 运行 WebSocket 连接
// @Description 运行 WebSocket 连接
// @Tags WebSocket
// @Accept  json
// @Produce json
// @Param   id path uint true "用户ID"
// @Success 200
// @Failure 400 {string} string "参数错误"
// @Failure 500 {string} string "内部错误"
// @Router /api/socket.io [get]
func RunSocket(c *gin.Context) {
	ws, err := upGrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	ws_server.InitClient(ws, c)
}
