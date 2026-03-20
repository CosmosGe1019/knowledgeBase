package AI_setting_dao

import (
	"context"
	"errors"
	"fmt"

	"rustpbx-backend/data"
	"rustpbx-backend/internal/model"

	"gorm.io/gorm"
)

type AISettingDAO struct {
	db *gorm.DB
}

var ErrNotFound = errors.New("记录不存在")

func New() *AISettingDAO {

	return &AISettingDAO{
		db: data.GetDB(),
	}
}

func (s *AISettingDAO) CreateAISetting(ctx context.Context, AISetting *model.AISetting) (*model.AISetting, error) {
	result := s.db.WithContext(ctx).Create(AISetting)
	if result.Error != nil {
		return nil, result.Error
	}
	return AISetting, nil

}

func (s *AISettingDAO) GetAISettingByID(ctx context.Context, ID uint) (*model.AISetting, error) {
	var AISetting model.AISetting
	result := s.db.WithContext(ctx).First(&AISetting, ID)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, result.Error
	}

	return &AISetting, nil

}

func (s *AISettingDAO) UpdateAISetting(ctx context.Context, AISetting *model.AISetting) error {
	if AISetting.ID == 0 {
		return ErrNotFound
	}
	var count int64
	if err := s.db.WithContext(ctx).
		Model(&model.AISetting{}).
		Where("id = ?", AISetting.ID).
		Count(&count).Error; err != nil {
		return fmt.Errorf("检查记录存在性失败: %w", err)
	}
	if count == 0 {
		return errors.New("记录不存在") // 明确返回不存在错误
	}

	result := s.db.WithContext(ctx).Where("id = ?", AISetting.ID).Updates(AISetting)
	if result.Error != nil {
		return result.Error
	}

	return nil

}

func (s *AISettingDAO) UpdateAISettingByUUID(ctx context.Context, AISetting *model.AISetting) error {
	if AISetting.UUID == "" {
		return ErrNotFound
	}
	result := s.db.WithContext(ctx).Where("uuid = ?", AISetting.UUID).Updates(AISetting)
	if result.Error != nil {
		return result.Error
	}

	return nil
}

// DeleteAISetting
func (s *AISettingDAO) DeleteAISetting(ctx context.Context, id uint) error {

	result := s.db.WithContext(ctx).Delete(&model.AISetting{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
func (s *AISettingDAO) DeleteAISettingByUUID(ctx context.Context, uuid string) error {

	var count int64
	if err := s.db.WithContext(ctx).
		Model(&model.AISetting{}).
		Where("uuid = ?", uuid).
		Count(&count).Error; err != nil {
		return fmt.Errorf("检查记录存在性失败: %w", err)
	}
	if count == 0 {
		return errors.New("记录不存在") // 明确返回不存在错误
	}

	result := s.db.WithContext(ctx).Where("uuid = ?", uuid).Delete(&model.AISetting{})

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// 前面是分页，后面的是列表
func Paginator(page, pageSize int) func(db *gorm.DB) *gorm.DB {
	//log.Logger.Info("正在分页")
	return func(db *gorm.DB) *gorm.DB {
		if page < 1 {
			page = 1
		}
		return db.Offset(pageSize * (page - 1)).Limit(pageSize)
	}
}

func (s *AISettingDAO) GetUserAISettings(ctx context.Context, page int, pageSize int, UserID uint) ([]*model.AISetting, error) {
	var AISettings []*model.AISetting
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	result := s.db.WithContext(ctx).
		Where("user_id = ?", UserID).
		Order("updated_at DESC").
		Scopes(Paginator(page, pageSize)).
		Find(&AISettings)

	if result.Error != nil {
		return nil, result.Error
	}

	return AISettings, nil
}

func (s *AISettingDAO) GetAISettingByUUID(ctx context.Context, uuid string) (*model.AISetting, error) {
	var AISetting model.AISetting
	err := s.db.WithContext(ctx).Where("uuid = ?", uuid).First(&AISetting).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &AISetting, nil
}
