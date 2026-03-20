package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var DB *gorm.DB

type UploadFile struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	Path      string         `gorm:"column:path" json:"path"`
	UserID    uint           `gorm:"type:int;comment:AI 用户id;foreignKey:UserID;references:users.id" json:"user_id"`
	CreatedAt time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt time.Time      `gorm:"comment:修改时间" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:逻辑删除字段" json:"deleted_at"`
}

type FileChunk struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	UUID        string         `gorm:"type:char(36);uniqueIndex;not null;comment:唯一标识" json:"uuid"`
	UserID      uint           `gorm:"type:int;comment:AI 用户id;foreignKey:UserID;references:users.id" json:"user_id"`
	FileID      uint           `gorm:"column:file_id;foreignKey:FileID;references:uploadfile.id" json:"file_id"`
	NamespaceID uint           `gorm:"column:namespace_id;foreignKey:NamespaceID;references:namespaces.id" json:"namespace_id"`
	SliceCount  int            `gorm:"column:slice_count;default:0" json:"slice_count"` // 切片数量
	CreatedAt   time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"comment:修改时间" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index;comment:逻辑删除字段" json:"deleted_at"`
}

type Chunk struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	FileChunkID uint           `gorm:"foreignKey:FileChunkID;references:FileChunk.ID" json:"file_chunk_id"`
	Data        string         `gorm:"column:data;type:text" json:"data"`
	CreatedAt   time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"comment:修改时间" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index;comment:逻辑删除字段" json:"deleted_at"`
}
type Namespace struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	UUID        string         `gorm:"type:char(36);uniqueIndex;not null;comment:唯一标识" json:"uuid"`
	Name        string         `gorm:"size:100" json:"name"`         // 命名空间名称（租户名称，唯一）
	Description string         `gorm:"type:text" json:"description"` // 描述
	UserID      uint           `gorm:"type:int;comment:AI 用户id;foreignKey:UserID;references:users.id" json:"user_id"`
	CreatedAt   time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"comment:修改时间" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index;comment:逻辑删除字段" json:"deleted_at"`
}

func (UploadFile) TableName() string {
	return "upload_files"
}

func (Namespace) TableName() string {
	return "namespaces"
}

func (FileChunk) TableName() string {
	return "file_chunks"
}

func (Chunk) TableName() string {
	return "chunks"
}

func (u *FileChunk) BeforeCreate(tx *gorm.DB) error {
	u.UUID = uuid.New().String()
	return nil
}

func (u *Namespace) BeforeCreate(tx *gorm.DB) error {
	u.UUID = uuid.New().String()
	return nil
}
