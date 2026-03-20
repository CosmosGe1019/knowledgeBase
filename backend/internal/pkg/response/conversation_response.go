package response

type ConversationResponse struct {
	ID          uint   `gorm:"primarykey" json:"id"`
	Name        string `gorm:"not null;comment:AI 设定名称" json:"name"`
	Desc        string `gorm:"comment:AI 设定描述" json:"desc"`
	Personality string `gorm:"comment:AI 人设" json:"personality"`
}
