package vague_search

import (
	"context"
	"rustpbx-backend/internal/model"

	"gorm.io/gorm"
)

type searchService struct {
	db *gorm.DB
}

func Paginator(page, pageSize int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if page < 1 {
			page = 1
		}
		return db.Offset(pageSize * (page - 1)).Limit(pageSize)
	}
}

func (s *searchService) AiSettingVagueSearch(ctx context.Context, req *model.SearchRequest) ([]*model.AISetting, int64, error) {
	var AISettings []*model.AISetting
	var count int64
	query := s.db.WithContext(ctx).Model(&model.AISetting{})
	//避免无参
	if req.Keywords != "" {
		query = query.Where("name LIKE ? OR desc LIKE ? OR personality LIKE ?",
			"%"+req.Keywords+"%", "%"+req.Keywords+"%", "%"+req.Keywords+"%")

	}
	if req.SortBy != "" {
		query = query.Order(req.SortBy + " " + req.SortOrder)
	}
	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}
	result := query.Scopes(Paginator(req.Page, req.PageSize)).Find(&AISettings)
	if result.Error != nil {
		return nil, 0, result.Error
	}
	return AISettings, count, nil

}
