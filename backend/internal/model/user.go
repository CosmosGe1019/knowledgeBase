package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// type Role string
// const (
//
//	RoleUser  Role = "user"  // 普通用户
//	RoleAdmin Role = "admin" // 管理员
//
// )
// type Status string
// const (
//
//	StatusActive   Status = "active"   // 激活状态
//	StatusInactive Status = "inactive" // 未激活状态
//
// )
type User struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	UUID      string         `gorm:"type:char(36);uniqueIndex;not null;comment:用户唯一标识" json:"uuid"`
	Name      string         `gorm:"type:varchar(100);not null;comment:用户名" json:"name"`
	Email     string         `gorm:"type:varchar(100);uniqueIndex;not null;comment:用户邮箱" json:"email"`
	Password  string         `gorm:"type:varchar(100);not null;comment:密码" json:"-"` // 密码字段不参与 JSON 序列化
	Avatar    string         `gorm:"type:varchar(20);comment:用户头像" json:"avater"`
	CreatedAt time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt time.Time      `gorm:"comment:修改时间" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:逻辑删除字段" json:"deleted_at,omitempty"`
}

// 创建用户前自动生成 UUID
func (u *User) BeforeCreate(tx *gorm.DB) error {
	u.UUID = uuid.New().String()
	return nil
}

type UserResponse struct {
	UUID     string `gorm:"type:char(36);uniqueIndex;not null;comment:用户唯一标识" json:"uuid"`
	Name     string `gorm:"type:varchar(100);not null;comment:用户名" json:"name"`
	Email    string `gorm:"type:varchar(100);uniqueIndex;not null;comment:用户邮箱" json:"email"`
	Password string `gorm:"type:varchar(100);not null;comment:密码" json:"-"` // 密码字段不参与 JSON 序列化
	Avatar   string `gorm:"type:varchar(20);not null;comment:用户头像" json:"avater"`
	// NamespaceID  string    `gorm:"column:namespace_id;size:100" json:"namespace_id"`            // 命名空间

}

func (u *User) ToModel() UserResponse {
	var UserResponse UserResponse
	UserResponse.UUID = u.UUID
	UserResponse.Name = u.Name
	UserResponse.Email = u.Email
	UserResponse.Password = u.Password
	UserResponse.Avatar = u.Avatar
	// UserResponse.NamespaceID=u.NamespaceID
	return UserResponse
}
