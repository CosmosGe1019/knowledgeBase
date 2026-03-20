package searchrequest

import (
	"context"
	"fmt"
	"rustpbx-backend/internal/model"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// 初始化测试数据库
func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("初始化数据库失败: %v", err)
	}

	// 自动迁移模型
	err = db.AutoMigrate(
		&model.User{},
		&model.Conversation{},
		&model.Message{},
		&model.AISetting{},
	)
	if err != nil {
		t.Fatalf("迁移模型失败: %v", err)
	}

	return db
}

// 测试搜索用户
func TestSearchService_SearchUsers(t *testing.T) {
	db := setupTestDB(t)
	service := NewSearchService(db)

	// 清空用户表
	db.Migrator().DropTable(&model.User{})
	db.AutoMigrate(&model.User{})

	// 插入测试数据
	testUsers := []model.User{
		{Name: "张三", Email: "zhangsan@example.com"},
		{Name: "李四", Email: "lisi@example.com"},
		{Name: "张三丰", Email: "zhang@example.com"},
	}

	for _, user := range testUsers {
		if err := db.Create(&user).Error; err != nil {
			t.Fatalf("创建测试用户失败: %v", err)
		}
	}

	tests := []struct {
		name      string
		request   *model.SearchRequest
		wantCount int64
	}{
		{
			name: "搜索姓名包含张的用户",
			request: &model.SearchRequest{
				Keywords: "张",
				Page:     1,
				PageSize: 10,
			},
			wantCount: 2,
		},
		{
			name: "搜索邮箱包含example的用户",
			request: &model.SearchRequest{
				Keywords: "example",
				Page:     1,
				PageSize: 10,
			},
			wantCount: 3,
		},
		{
			name: "搜索不存在的关键词",
			request: &model.SearchRequest{
				Keywords: "王五",
				Page:     1,
				PageSize: 10,
			},
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users, count, err := service.SearchUsers(context.Background(), tt.request)
			assert.NoError(t, err)
			assert.Equal(t, tt.wantCount, count)
			assert.Len(t, users, int(tt.wantCount))

			// 修正：检查Email而非Name
			if tt.name == "搜索邮箱包含example的用户" {
				for _, user := range users {
					assert.Contains(t, user.Email, tt.request.Keywords)
				}
			} else {
				for _, user := range users {
					assert.Contains(t, user.Name, tt.request.Keywords)
				}
			}
		})
	}
}

// 测试搜索会话
func TestSearchService_SearchConversations(t *testing.T) {
	db := setupTestDB(t)
	service := NewSearchService(db)

	// 清空会话表和消息表
	db.Migrator().DropTable(&model.Message{}, &model.Conversation{})
	db.AutoMigrate(&model.Conversation{}, &model.Message{})

	// 插入测试数据
	testConversations := []model.Conversation{
		{
			Title:  "技术讨论",
			UserID: 1,
			Messages: []model.Message{
				{Role: 0, Content: "这是一个技术讨论会话"},
			},
		},
		{
			Title:  "产品规划",
			UserID: 1,
			Messages: []model.Message{
				{Role: 0, Content: "关于新产品的规划会议"},
			},
		},
		{
			Title:  "技术交流",
			UserID: 1,
			Messages: []model.Message{
				{Role: 0, Content: "分享技术经验"},
			},
		},
	}

	for _, conv := range testConversations {
		if err := db.Create(&conv).Error; err != nil {
			t.Fatalf("创建测试会话失败: %v", err)
		}
	}

	tests := []struct {
		name      string
		request   *model.SearchRequest
		wantCount int64
	}{
		{
			name: "搜索标题包含技术的会话",
			request: &model.SearchRequest{
				Keywords: "技术",
				Page:     1,
				PageSize: 10,
			},
			wantCount: 2,
		},
		{
			name: "搜索消息包含规划的会话",
			request: &model.SearchRequest{
				Keywords: "规划",
				Page:     1,
				PageSize: 10,
			},
			wantCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			convs, count, err := service.SearchConversations(context.Background(), tt.request)
			assert.NoError(t, err)
			assert.Equal(t, tt.wantCount, count)
			assert.Len(t, convs, int(tt.wantCount))
		})
	}
}

// 测试搜索消息
func TestSearchService_SearchMessages(t *testing.T) {
	db := setupTestDB(t)
	service := NewSearchService(db)

	// 插入测试数据
	testMessages := []model.Message{
		{Content: "你好，请问这个功能如何实现？"},
		{Content: "我正在研究SQLite的模糊搜索功能"},
		{Content: "GORM是一个强大的ORM库"},
	}

	for _, msg := range testMessages {
		if err := db.Create(&msg).Error; err != nil {
			t.Fatalf("创建测试消息失败: %v", err)
		}
	}

	tests := []struct {
		name      string
		request   *model.SearchRequest
		wantCount int64
	}{
		{
			name: "搜索包含SQLite的消息",
			request: &model.SearchRequest{
				Keywords: "SQLite",
				Page:     1,
				PageSize: 10,
			},
			wantCount: 1,
		},
		{
			name: "搜索包含功能的消息",
			request: &model.SearchRequest{
				Keywords: "功能",
				Page:     1,
				PageSize: 10,
			},
			wantCount: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			messages, count, err := service.SearchMessages(context.Background(), tt.request)
			assert.NoError(t, err)
			assert.Equal(t, tt.wantCount, count)
			assert.Len(t, messages, int(tt.wantCount))
		})
	}
}

// 测试搜索AI设置
func TestSearchService_SearchAISettings(t *testing.T) {
	db := setupTestDB(t)
	service := NewSearchService(db)

	// 插入测试数据
	testSettings := []model.AISetting{
		{Name: "智能助手", Desc: "这是一个通用的AI助手", Personality: "友好"},
		{Name: "编程助手", Desc: "专注于编程问题解答", Personality: "专业"},
		{Name: "客服助手", Desc: "提供客户服务支持", Personality: "耐心"},
	}

	for _, setting := range testSettings {
		if err := db.Create(&setting).Error; err != nil {
			t.Fatalf("创建测试AI设置失败: %v", err)
		}
	}

	tests := []struct {
		name      string
		request   *model.SearchRequest
		wantCount int64
	}{
		{
			name: "搜索名称包含助手的设置",
			request: &model.SearchRequest{
				Keywords: "助手",
				Page:     1,
				PageSize: 10,
			},
			wantCount: 3,
		},
		{
			name: "搜索描述包含编程的设置",
			request: &model.SearchRequest{
				Keywords: "编程",
				Page:     1,
				PageSize: 10,
			},
			wantCount: 1,
		},
		{
			name: "搜索性格包含友好的设置",
			request: &model.SearchRequest{
				Keywords: "友好",
				Page:     1,
				PageSize: 10,
			},
			wantCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			settings, count, err := service.SearchAISettings(context.Background(), tt.request)
			assert.NoError(t, err)
			assert.Equal(t, tt.wantCount, count)
			assert.Len(t, settings, int(tt.wantCount))
		})
	}
}

// 测试分页功能
func TestPaginator(t *testing.T) {
	db := setupTestDB(t)
	service := NewSearchService(db)

	// 插入10条测试数据
	for i := 1; i <= 10; i++ {
		user := model.User{Name: fmt.Sprintf("用户%d", i), Email: fmt.Sprintf("user%d@example.com", i)}
		if err := db.Create(&user).Error; err != nil {
			t.Fatalf("创建测试用户失败: %v", err)
		}
	}

	tests := []struct {
		name      string
		page      int
		pageSize  int
		wantCount int
	}{
		{
			name:      "第一页，每页5条",
			page:      1,
			pageSize:  5,
			wantCount: 5,
		},
		{
			name:      "第二页，每页5条",
			page:      2,
			pageSize:  5,
			wantCount: 5,
		},
		{
			name:      "第一页，每页10条",
			page:      1,
			pageSize:  10,
			wantCount: 10,
		},
		{
			name:      "非法页码（负数）",
			page:      -1,
			pageSize:  5,
			wantCount: 5, // 应该自动修正为第1页
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &model.SearchRequest{
				Keywords: "",
				Page:     tt.page,
				PageSize: tt.pageSize,
			}

			users, count, err := service.SearchUsers(context.Background(), req)
			assert.NoError(t, err)
			assert.Equal(t, int64(10), count) // 总数应为10
			assert.Len(t, users, tt.wantCount)
		})
	}
}
