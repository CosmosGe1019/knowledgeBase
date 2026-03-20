package data

import (
	"fmt"
	"os"
	"path/filepath"
	"rustpbx-backend/internal/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var db *gorm.DB

// InitDB 初始化数据库连接
func InitDB(dbPath string) error {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return fmt.Errorf("创建数据库目录失败: %v", err)
	}

	// 连接数据库
	var err error
	db, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("连接数据库失败: %v", err)
	}
	// 自动迁移模型
	if err := migrateModels(); err != nil {
		return fmt.Errorf("迁移数据库模型失败: %v", err)
	}
	return nil
}

// GetDB 获取数据库连接
func GetDB() *gorm.DB {
	return db
}

// 用于测试
func SetDB(testDB *gorm.DB) {
	db = testDB
}

// migrateModels 迁移数据库模型
func migrateModels() error {
	return db.AutoMigrate(
		&model.AISetting{},
		&model.Conversation{},
		&model.Message{},
		&model.User{},
		&model.FileChunk{},
		&model.Namespace{},
		&model.UploadFile{},
		&model.Chunk{},
	)
}
