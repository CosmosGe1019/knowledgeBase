package model

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"time"
)

type Conversation struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	UUID      string         `gorm:"type:char(36);uniqueIndex;not null;comment:会话唯一标识" json:"uuid"`
	Title     string         `gorm:"not null;comment:会话标题" json:"title"`
	UserID    uint           `gorm:"not null;index;comment:用户 ID" json:"user_id"`
	SettingID uint           `gorm:"not null;index;comment:AI 设定 ID" json:"setting_id"`
	Messages  []Message      `gorm:"foreignKey:ConversationID" json:"messages"`
	CreatedAt time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt time.Time      `gorm:"comment:修改时间" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:逻辑删除字段" json:"deleted_at"`
}

type Message struct {
	ID               uint           `gorm:"primarykey" json:"id"`
	UUID             string         `gorm:"type:char(36);uniqueIndex;not null;comment:消息唯一标识" json:"uuid"`
	ConversationID   uint           `gorm:"index;comment:会话 ID" json:"conversation_id"`
	ConversationUUID string         `gorm:"index;comment:会话 ID" json:"conversation_uuid"`
	Role             int            `gorm:"not null;comment:消息角色:0-用户,1-助手" json:"role"`
	Content          string         `gorm:"not null;comment:消息内容" json:"content"`
	Sequence         uint           `gorm:"not null;comment:消息序号" json:"sequence"`
	CreatedAt        time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt        time.Time      `gorm:"comment:修改时间" json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index;comment:逻辑删除字段" json:"deleted_at"`
}

type ConversationRespond struct {
	UUID      string    `gorm:"type:char(36);uniqueIndex;not null;comment:会话唯一标识" json:"uuid"`
	Title     string    `gorm:"not null;comment:会话标题" json:"title"`
	UserID    uint      `gorm:"not null;index;comment:用户 ID" json:"user_id"`
	SettingID uint      `gorm:"not null;index;comment:AI 设定 ID" json:"setting_id"`
	Messages  []Message `gorm:"foreignKey:ConversationID" json:"messages"`
}
type MessageRespond struct {
	UUID             string `gorm:"type:char(36);uniqueIndex;not null;comment:消息唯一标识" json:"uuid"`
	ConversationUUID string `gorm:"index;comment:会话 ID" json:"conversation_uuid"`
	Role             int    `gorm:"not null;comment:消息角色:0-用户,1-助手" json:"role"`
	Content          string `gorm:"not null;comment:消息内容" json:"content"`
	Sequence         uint   `gorm:"not null;comment:消息序号" json:"sequence"`
}

func (con *Conversation) ToModel() ConversationRespond {
	var ConversationRespond ConversationRespond
	ConversationRespond.Title = con.Title
	ConversationRespond.UserID = con.UserID
	ConversationRespond.UUID = con.UUID
	ConversationRespond.SettingID = con.SettingID
	ConversationRespond.Messages = con.Messages
	return ConversationRespond
}
func (ms *Message) ToModel() MessageRespond {
	var MessageRespond MessageRespond
	MessageRespond.UUID = ms.UUID
	MessageRespond.ConversationUUID = ms.ConversationUUID
	MessageRespond.Role = ms.Role
	MessageRespond.Content = ms.Content
	MessageRespond.Sequence = ms.Sequence
	return MessageRespond
}
func (u *Message) BeforeCreate(tx *gorm.DB) error {
	u.UUID = uuid.New().String()
	return nil
}
func (u *Conversation) BeforeCreate(tx *gorm.DB) error {
	u.UUID = uuid.New().String()
	return nil
}
