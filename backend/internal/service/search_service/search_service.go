package searchrequest

import (
	"context"
	"fmt"
	"gorm.io/gorm"
	"rustpbx-backend/internal/model"
)

type SearchService struct {
	db *gorm.DB
}

func NewSearchService(db *gorm.DB) *SearchService {
	return &SearchService{db: db}
}
func Paginator(page, pageSize int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if page < 1 {
			page = 1
		}
		return db.Offset(pageSize * (page - 1)).Limit(pageSize)
	}
}

// 搜索用户
func (s *SearchService) SearchUsers(ctx context.Context, req *model.SearchRequest) ([]*model.User, int64, error) {
	var (
		users []*model.User
		count int64
	)
	query := s.db.WithContext(ctx).Model(&model.User{})
	// 模糊搜索
	if req.Keywords != "" {
		query = query.Where("name LIKE ? OR email LIKE ?",
			"%"+req.Keywords+"%", "%"+req.Keywords+"%")
	}

	// 排序
	if req.SortBy != "" {
		query = query.Order(fmt.Sprintf("%s %s", req.SortBy, req.SortOrder))
	}

	// 统计总数
	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := Paginator(req.Page, req.PageSize)
	if err := query.Scopes(offset).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, count, nil
}

// 搜索会话
func (s *SearchService) SearchConversations(ctx context.Context, req *model.SearchRequest) ([]*model.Conversation, int64, error) {
	var (
		convs []*model.Conversation
		count int64
	)
	query := s.db.WithContext(ctx).Model(&model.Conversation{})
	if req.Keywords != "" {
		// 使用子查询搜索关联的消息表
		query = query.Where("title LIKE ?", "%"+req.Keywords+"%").
			Or("id IN (SELECT conversation_id FROM messages WHERE content LIKE ?)", "%"+req.Keywords+"%")
	}
	if req.SortBy != "" {
		query = query.Order(fmt.Sprintf("%s %s", req.SortBy, req.SortOrder))
	}
	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}
	offset := Paginator(req.Page, req.PageSize)
	if err := query.Scopes(offset).Find(&convs).Error; err != nil {
		return nil, 0, err
	}
	return convs, count, nil
}

// 搜索消息
func (s *SearchService) SearchMessages(ctx context.Context, req *model.SearchRequest) ([]*model.Message, int64, error) {
	var (
		messages []*model.Message
		count    int64
	)

	query := s.db.WithContext(ctx).Model(&model.Message{})

	if req.Keywords != "" {
		query = query.Where("content LIKE ?", "%"+req.Keywords+"%")
	}

	if req.SortBy != "" {
		query = query.Order(fmt.Sprintf("%s %s", req.SortBy, req.SortOrder))
	}

	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	offset := Paginator(req.Page, req.PageSize)
	if err := query.Scopes(offset).Find(&messages).Error; err != nil {
		return nil, 0, err
	}
	return messages, count, nil
}

// 搜索AI设置
func (s *SearchService) SearchAISettings(ctx context.Context, req *model.SearchRequest) ([]*model.AISetting, int64, error) {
	var (
		settings []*model.AISetting
		count    int64
	)

	query := s.db.WithContext(ctx).Model(&model.AISetting{})

	if req.Keywords != "" {
		query = query.Where("name LIKE ? OR `desc` LIKE ? OR personality LIKE ?",
			"%"+req.Keywords+"%", "%"+req.Keywords+"%", "%"+req.Keywords+"%")
	}

	if req.SortBy != "" {
		query = query.Order(fmt.Sprintf("%s %s", req.SortBy, req.SortOrder))
	}

	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	offset := Paginator(req.Page, req.PageSize)
	if err := query.Scopes(offset).Find(&settings).Error; err != nil {
		return nil, 0, err
	}

	return settings, count, nil
}
