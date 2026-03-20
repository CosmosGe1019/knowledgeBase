package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AISetting struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	UUID        string         `gorm:"type:char(36);uniqueIndex;not null;comment:AI 设定唯一标识" json:"uuid"`
	UserID      uint           `gorm:"type:int;comment:AI 用户id" json:"user_id"`
	Name        string         `gorm:"not null;comment:AI 设定名称" json:"name"`
	Desc        string         `gorm:"comment:AI 设定描述" json:"desc"`
	Personality string         `gorm:"comment:AI 人设" json:"personality"`
	CreatedAt   time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"comment:修改时间" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index;comment:逻辑删除字段" json:"deleted_at"`
}
type AISettingRes struct {
	UUID        string `gorm:"type:char(36);uniqueIndex;not null;comment:AI 设定唯一标识" json:"uuid"`
	UserID      uint   `gorm:"type:int;comment:AI 用户id" json:"user_id"`
	Name        string `gorm:"not null;comment:AI 设定名称" json:"name"`
	Desc        string `gorm:"comment:AI 设定描述" json:"desc"`
	Personality string `gorm:"comment:AI 人设" json:"personality"`
}

func (A *AISetting) ToModel() AISettingRes {
	var aiSettingRes AISettingRes
	aiSettingRes.Desc = A.Desc
	aiSettingRes.UUID = A.UUID
	aiSettingRes.UserID = A.UserID
	aiSettingRes.Name = A.Name
	aiSettingRes.Personality = A.Personality
	return aiSettingRes
}
func (u *AISetting) BeforeCreate(tx *gorm.DB) error {
	u.UUID = uuid.New().String()
	return nil
}
