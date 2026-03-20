package conversation_dao

import (
	"context"
	"errors"
	"rustpbx-backend/data"
	"rustpbx-backend/internal/model"

	"gorm.io/gorm"
)

var ErrNotFound = errors.New("记录不存在")

type ConversationDAO struct {
	db *gorm.DB
}

func New() *ConversationDAO {
	return &ConversationDAO{
		db: data.GetDB(),
	}
}

// CreateConversation创建对话
func (s *ConversationDAO) CreateConversation(ctx context.Context, conversation *model.Conversation) (*model.Conversation, error) {
	result := s.db.WithContext(ctx).Create(conversation)
	if result.Error != nil {
		return nil, result.Error
	}
	return conversation, nil
}

// GetConversationBtID根据主键 id获取对话
func (s *ConversationDAO) GetConversationByID(ctx context.Context, id *model.Conversation) (*model.Conversation, error) {
	var conversation model.Conversation
	result := s.db.WithContext(ctx).First(&conversation, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, result.Error
	}
	return &conversation, nil
}

// uuid获取对话
func (s *ConversationDAO) GetConversationByUUID(ctx context.Context, uuid *model.Conversation) (*model.Conversation, error) {
	var conversation model.Conversation
	result := s.db.WithContext(ctx).First(&conversation, uuid)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, result.Error
	}
	return &conversation, nil
}

// Paginator 分页器
func Paginator(page, pageSize int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if page < 1 {
			page = 1
		}
		return db.Offset(pageSize * (page - 1)).Limit(pageSize)
	}
}

// GetUserConversations 获取用户的所有对话
func (s *ConversationDAO) GetUserConversations(ctx context.Context, page int, pageSize int, UserID uint) ([]*model.Conversation, error) {
	var conversations []*model.Conversation
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	result := s.db.WithContext(ctx).
		Where("user_id = ? ", UserID).
		Order("updated_at DESC").
		Scopes(Paginator(page, pageSize)).
		Find(&conversations)
	if result.Error != nil {
		return nil, result.Error
	}
	return conversations, nil
}

// UpdateConversation 更新对话
func (s *ConversationDAO) UpdateConversationById(ctx context.Context, conversation *model.Conversation) error {
	// result := s.db.WithContext(ctx).Save(conversation)
	// return result.Error
	if conversation.ID == 0 {
		return ErrNotFound
	}
	result := s.db.WithContext(ctx).Where("id = ?", conversation.ID).Updates(conversation)
	if result.Error != nil {
		return result.Error
	}

	return nil
}

func (s *ConversationDAO) UpdateConversationByUUId(ctx context.Context, conversation *model.Conversation) error {
	// result := s.db.WithContext(ctx).Save(conversation)
	// return result.Error
	if conversation.UUID == "" {
		return ErrNotFound
	}
	result := s.db.WithContext(ctx).Where("uuid = ?", conversation.UUID).Updates(conversation)
	if result.Error != nil {
		return result.Error
	}

	return nil
}

// DeleteConversation 删除对话
func (s *ConversationDAO) DeleteConversation(ctx context.Context, id uint) error {
	result := s.db.WithContext(ctx).Delete(&model.Conversation{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
func (s *ConversationDAO) DeleteConversationByUUID(ctx context.Context, uuid string) error {
	result := s.db.WithContext(ctx).Where("uuid = ?", uuid).Delete(&model.Conversation{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// AddMessage 添加消息到对话
func (s *ConversationDAO) AddMessage(ctx context.Context, message *model.Message) (*model.Message, error) {
	result := s.db.WithContext(ctx).Create(message)
	if result.Error != nil {
		return nil, result.Error
	}
	return message, nil
}

// GetMessagesByConversationID 获取对话的所有消息
func (s *ConversationDAO) GetMessagesByConversationID(ctx context.Context, conversationID uint, page int, pageSize int) ([]*model.Message, error) {
	var messages []*model.Message
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	result := s.db.WithContext(ctx).
		Where("conversation_id = ? ", conversationID).
		Order("sequence ASC").
		Scopes(Paginator(page, pageSize)).
		Find(&messages)
	if result.Error != nil {
		return nil, result.Error
	}
	return messages, nil
}
func (s *ConversationDAO) GetMessagesByConversationUUID(ctx context.Context, conversationUUID string, page int, pageSize int) ([]*model.Message, error) {
	var messages []*model.Message
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	result := s.db.WithContext(ctx).
		Where("conversation_uuid = ? ", conversationUUID).
		Order("sequence ASC").
		Scopes(Paginator(page, pageSize)).
		Find(&messages)
	if result.Error != nil {
		return nil, result.Error
	}
	return messages, nil
}

// GetMaxMessageSequence 获取对话中当前最大消息序号
func (s *ConversationDAO) GetMaxMessageSequence(ctx context.Context, conversationID uint) (uint, error) {
	var maxSequence uint
	err := s.db.WithContext(ctx).
		Model(&model.Message{}).
		Where("conversation_id = ? ", conversationID).
		Select("COALESCE(MAX(sequence), 0)").
		Row().
		Scan(&maxSequence)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, nil // 没有消息时返回0
		}
		return 0, err
	}

	return maxSequence, nil
}
func (s *ConversationDAO) GetMaxMessageSequenceByUUID(ctx context.Context, conversationID string) (uint, error) {
	var maxSequence uint
	err := s.db.WithContext(ctx).
		Model(&model.Message{}).
		Where("conversation_uuid = ? ", conversationID).
		Select("COALESCE(MAX(sequence), 0)").
		Row().
		Scan(&maxSequence)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, nil // 没有消息时返回0
		}
		return 0, err
	}

	return maxSequence, nil
}
