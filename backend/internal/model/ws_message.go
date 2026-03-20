package model

type WsMessage struct {
	Type string      `json:"type"` // 消息类型 number, ping, stop, message, setting, llmRes, webrtc-offer
	Data interface{} `json:"data"` // 消息数据
}

type ConvMsg struct {
	ID             uint   `gorm:"primarykey" json:"id"`
	ConversationID uint   `gorm:"index;comment:会话 ID" json:"conversation_id"`
	Role           int    `gorm:"not null;comment:消息角色:0-用户,1-助手" json:"role"`
	Content        string `gorm:"not null;comment:消息内容" json:"content"`
	Sequence       uint   `gorm:"not null;comment:消息序号" json:"sequence"`
}
