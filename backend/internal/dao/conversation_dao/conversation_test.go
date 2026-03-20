package conversation_dao

import (
	"context"
	"rustpbx-backend/data"
	"rustpbx-backend/internal/model"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 测试套件
type ConversationDAOTestSuite struct {
	suite.Suite
	db      *gorm.DB
	ctx     context.Context
	dao     *ConversationDAO
	userID  uint   // 测试用用户ID
	uuidStr string // 唯一UUID前缀，避免冲突
}

// 初始化测试套件（仅执行一次）
func (s *ConversationDAOTestSuite) SetupSuite() {
	// 初始化内存数据库，不启用外键约束
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // 输出SQL日志，便于调试
	})
	assert.NoError(s.T(), err, "初始化内存数据库失败")

	// 迁移模型（不设置外键约束）
	err = db.AutoMigrate(
		&model.Conversation{},
		&model.Message{},
		&model.User{},
	)
	assert.NoError(s.T(), err, "迁移模型失败")

	// 设置全局DB
	data.SetDB(db)
	s.db = db
	s.ctx = context.Background()
	s.dao = New()

	// 初始化测试用户
	testUser := &model.User{Name: "test_user", Email: "test@example.com"}
	db.Create(testUser)
	s.userID = testUser.ID

	// 生成唯一UUID前缀，避免测试数据冲突
	s.uuidStr = uuid.New().String()[:8]
}

// 每个测试用例前清理数据
func (s *ConversationDAOTestSuite) SetupTest() {
	// 物理删除所有记录（包括软删除）
	tables := []interface{}{&model.Message{}, &model.Conversation{}, &model.User{}}
	for _, table := range tables {
		assert.NoError(s.T(), s.db.Unscoped().
			Session(&gorm.Session{AllowGlobalUpdate: true}).
			Delete(table).Error)
	}

	// 重新创建测试用户，确保每次测试有干净的数据
	testUser := &model.User{Name: "test_user", Email: "test@example.com"}
	s.db.Create(testUser)
	s.userID = testUser.ID
}

// 生成唯一对话数据（避免冲突）
func (s *ConversationDAOTestSuite) newTestConversation() *model.Conversation {
	return &model.Conversation{
		UUID:   s.uuidStr + "-conv-" + uuid.New().String()[:8],
		UserID: s.userID,
		Title:  "测试对话-" + uuid.New().String()[:4],
	}
}

// 生成唯一消息数据
func (s *ConversationDAOTestSuite) newTestMessage(convID uint, convUUID string, sequence uint) *model.Message {
	return &model.Message{
		UUID:             s.uuidStr + "-msg-" + uuid.New().String()[:8],
		ConversationID:   convID,
		ConversationUUID: convUUID,
		Content:          "测试消息-" + uuid.New().String()[:4],
		Sequence:         sequence,
	}
}

// 测试 CreateConversation
func (s *ConversationDAOTestSuite) TestCreateConversation() {
	t := s.T()
	ctx := s.ctx

	t.Run("正常创建对话", func(t *testing.T) {
		conv := s.newTestConversation()
		created, err := s.dao.CreateConversation(ctx, conv)

		assert.NoError(t, err)
		assert.NotZero(t, created.ID) // ID应自动生成
		assert.Equal(t, conv.Title, created.Title)
		assert.Equal(t, conv.UserID, created.UserID)

		// 验证数据库记录
		var saved model.Conversation
		s.db.First(&saved, created.ID)
		assert.Equal(t, conv.UUID, saved.UUID)
	})

	t.Run("使用无效用户ID创建对话（无外键约束，应成功）", func(t *testing.T) {
		// 不验证外键，所以可以使用无效UserID创建
		invalidConv := &model.Conversation{
			UUID:   s.uuidStr + "-invalid",
			UserID: 99999, // 不存在的用户ID
			Title:  "无效用户对话",
		}
		created, err := s.dao.CreateConversation(ctx, invalidConv)

		assert.NoError(t, err, "无外键约束时应创建成功")
		assert.NotNil(t, created, "应返回创建的对话")
		assert.Equal(t, invalidConv.Title, created.Title)
	})
}

// 测试 GetConversationByID
func (s *ConversationDAOTestSuite) TestGetConversationByID() {
	t := s.T()
	ctx := s.ctx

	// 准备测试数据
	conv := s.newTestConversation()
	s.db.Create(conv)

	t.Run("查询存在的ID", func(t *testing.T) {
		retrieved, err := s.dao.GetConversationByID(ctx, &model.Conversation{ID: conv.ID})

		assert.NoError(t, err)
		assert.NotNil(t, retrieved)
		assert.Equal(t, conv.ID, retrieved.ID)
		assert.Equal(t, conv.Title, retrieved.Title)
	})

	t.Run("查询不存在的ID", func(t *testing.T) {
		retrieved, err := s.dao.GetConversationByID(ctx, &model.Conversation{ID: 99999})

		assert.Error(t, err)
		assert.Nil(t, retrieved)
		assert.Equal(t, ErrNotFound, err)
	})

	t.Run("查询已软删除的ID", func(t *testing.T) {
		// 软删除对话
		s.db.Delete(conv)

		retrieved, err := s.dao.GetConversationByID(ctx, &model.Conversation{ID: conv.ID})

		assert.Error(t, err)
		assert.Nil(t, retrieved)
		assert.Equal(t, ErrNotFound, err)
	})
}

// 测试 GetConversationByUUID
func (s *ConversationDAOTestSuite) TestGetConversationByUUID() {
	t := s.T()
	ctx := s.ctx

	// 准备测试数据
	conv := s.newTestConversation()
	s.db.Create(conv)

	t.Run("查询存在的UUID", func(t *testing.T) {
		retrieved, err := s.dao.GetConversationByUUID(ctx, &model.Conversation{UUID: conv.UUID})

		assert.NoError(t, err)
		assert.NotNil(t, retrieved)
		assert.Equal(t, conv.UUID, retrieved.UUID)
	})

	t.Run("查询不存在的UUID", func(t *testing.T) {
		retrieved, err := s.dao.GetConversationByUUID(ctx, &model.Conversation{UUID: "invalid-uuid"})

		assert.Error(t, err)
		assert.Nil(t, retrieved)
		assert.Equal(t, ErrNotFound, err)
	})
}

// 测试 GetUserConversations（分页）
func (s *ConversationDAOTestSuite) TestGetUserConversations() {
	t := s.T()
	ctx := s.ctx
	userID := s.userID

	// 批量创建15条对话（用于测试分页）
	for i := 0; i < 15; i++ {
		conv := s.newTestConversation()
		conv.UserID = userID
		conv.UpdatedAt = time.Now().Add(time.Duration(i) * time.Minute) // 按时间排序
		s.db.Create(conv)
	}

	t.Run("正常分页（第1页，10条/页）", func(t *testing.T) {
		convs, err := s.dao.GetUserConversations(ctx, 1, 10, userID)

		assert.NoError(t, err)
		assert.Len(t, convs, 10) // 第1页返回10条
		// 验证排序（最新更新在前）
		assert.True(t, convs[0].UpdatedAt.After(convs[1].UpdatedAt))
	})

	t.Run("分页参数无效（page=0，pageSize=0）", func(t *testing.T) {
		// 无效参数应使用默认值（page=1，pageSize=10）
		convs, err := s.dao.GetUserConversations(ctx, 0, 0, userID)

		assert.NoError(t, err)
		assert.Len(t, convs, 10)
	})

	t.Run("分页到最后一页（第2页）", func(t *testing.T) {
		convs, err := s.dao.GetUserConversations(ctx, 2, 10, userID)

		assert.NoError(t, err)
		assert.Len(t, convs, 5) // 剩余5条
	})

	t.Run("用户无对话", func(t *testing.T) {
		// 查询不存在的用户ID
		convs, err := s.dao.GetUserConversations(ctx, 1, 10, 99999)

		assert.NoError(t, err)
		assert.Empty(t, convs)
	})
}

// 测试 UpdateConversationById
func (s *ConversationDAOTestSuite) TestUpdateConversationById() {
	t := s.T()
	ctx := s.ctx

	// 准备测试数据
	conv := s.newTestConversation()
	s.db.Create(conv)

	t.Run("正常更新", func(t *testing.T) {
		conv.Title = "更新后的标题"
		err := s.dao.UpdateConversationById(ctx, conv)

		assert.NoError(t, err)
		// 验证更新结果
		var updated model.Conversation
		s.db.First(&updated, conv.ID)
		assert.Equal(t, "更新后的标题", updated.Title)
	})

	t.Run("ID为0（无效）", func(t *testing.T) {
		conv.ID = 0 // 重置为无效ID
		err := s.dao.UpdateConversationById(ctx, conv)

		assert.Error(t, err)
		assert.Equal(t, ErrNotFound, err)
	})

	t.Run("更新不存在的ID", func(t *testing.T) {
		invalidConv := &model.Conversation{
			ID:    99999,
			Title: "无效更新",
		}
		err := s.dao.UpdateConversationById(ctx, invalidConv)

		assert.NoError(t, err) // GORM允许更新不存在的记录，无错误
	})
}

// 测试 UpdateConversationByUUId
func (s *ConversationDAOTestSuite) TestUpdateConversationByUUId() {
	t := s.T()
	ctx := s.ctx

	// 准备测试数据
	conv := s.newTestConversation()
	s.db.Create(conv)

	t.Run("正常更新", func(t *testing.T) {
		conv.Title = "UUID更新后的标题"
		err := s.dao.UpdateConversationByUUId(ctx, conv)

		assert.NoError(t, err)
		// 验证更新结果
		var updated model.Conversation
		s.db.Where("uuid = ?", conv.UUID).First(&updated)
		assert.Equal(t, "UUID更新后的标题", updated.Title)
	})

	t.Run("UUID为空", func(t *testing.T) {
		conv.UUID = "" // 清空UUID
		err := s.dao.UpdateConversationByUUId(ctx, conv)

		assert.Error(t, err)
		assert.Equal(t, ErrNotFound, err)
	})
}

// 测试 DeleteConversation（按ID）
func (s *ConversationDAOTestSuite) TestDeleteConversation() {
	t := s.T()
	ctx := s.ctx

	// 准备测试数据
	conv := s.newTestConversation()
	s.db.Create(conv)

	t.Run("删除存在的ID", func(t *testing.T) {
		err := s.dao.DeleteConversation(ctx, conv.ID)

		assert.NoError(t, err)
		// 验证删除（软删除）
		var deleted model.Conversation
		err = s.db.First(&deleted, conv.ID).Error
		assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
		// 验证记录被标记删除
		s.db.Unscoped().First(&deleted, conv.ID)
		assert.NotZero(t, deleted.DeletedAt)
	})

	t.Run("删除不存在的ID", func(t *testing.T) {
		err := s.dao.DeleteConversation(ctx, 99999)

		assert.Error(t, err)
		assert.Equal(t, ErrNotFound, err)
	})
}

// 测试 DeleteConversationByUUID
func (s *ConversationDAOTestSuite) TestDeleteConversationByUUID() {
	t := s.T()
	ctx := s.ctx

	// 准备测试数据
	conv := s.newTestConversation()
	s.db.Create(conv)

	t.Run("删除存在的UUID", func(t *testing.T) {
		err := s.dao.DeleteConversationByUUID(ctx, conv.UUID)

		assert.NoError(t, err)
		// 验证删除
		var deleted model.Conversation
		err = s.db.Where("uuid = ?", conv.UUID).First(&deleted).Error
		assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
	})

	t.Run("删除不存在的UUID", func(t *testing.T) {
		err := s.dao.DeleteConversationByUUID(ctx, "invalid-uuid")

		assert.Error(t, err)
		assert.Equal(t, ErrNotFound, err)
	})
}

// 测试 AddMessage
func (s *ConversationDAOTestSuite) TestAddMessage() {
	t := s.T()
	ctx := s.ctx

	// 准备对话数据
	conv := s.newTestConversation()
	s.db.Create(conv)

	t.Run("正常添加消息", func(t *testing.T) {
		msg := s.newTestMessage(conv.ID, conv.UUID, 1)
		created, err := s.dao.AddMessage(ctx, msg)

		assert.NoError(t, err)
		assert.NotZero(t, created.ID)
		assert.Equal(t, conv.ID, created.ConversationID)
	})

	t.Run("添加消息到不存在的对话（无外键约束，应成功）", func(t *testing.T) {
		// 无外键约束，可添加到不存在的对话
		invalidMsg := &model.Message{
			ConversationID: 99999,
			Content:        "无效对话的消息",
		}
		created, err := s.dao.AddMessage(ctx, invalidMsg)

		assert.NoError(t, err, "无外键约束时应创建成功")
		assert.NotNil(t, created, "应返回创建的消息")
	})
}

// 测试 GetMessagesByConversationID
func (s *ConversationDAOTestSuite) TestGetMessagesByConversationID() {
	t := s.T()
	ctx := s.ctx

	// 准备对话和消息
	conv := s.newTestConversation()
	s.db.Create(conv)
	// 添加3条消息（序号1-3）
	for i := 1; i <= 3; i++ {
		msg := s.newTestMessage(conv.ID, conv.UUID, uint(i))
		s.db.Create(msg)
	}

	t.Run("查询存在的对话消息", func(t *testing.T) {
		messages, err := s.dao.GetMessagesByConversationID(ctx, conv.ID, 1, 10)

		assert.NoError(t, err)
		assert.Len(t, messages, 3)                     // 分页默认10条，返回全部
		assert.Equal(t, uint(1), messages[0].Sequence) // 按序号升序
		assert.Equal(t, uint(3), messages[2].Sequence)
	})

	t.Run("对话无消息", func(t *testing.T) {
		// 创建新对话（无消息）
		newConv := s.newTestConversation()
		s.db.Create(newConv)

		messages, err := s.dao.GetMessagesByConversationID(ctx, newConv.ID, 1, 10)

		assert.NoError(t, err)
		assert.Empty(t, messages)
	})
}

// 测试 GetMessagesByConversationUUID
func (s *ConversationDAOTestSuite) TestGetMessagesByConversationUUID() {
	t := s.T()
	ctx := s.ctx

	// 准备对话和消息
	conv := s.newTestConversation()
	s.db.Create(conv)
	// 添加2条消息
	for i := 1; i <= 2; i++ {
		msg := s.newTestMessage(conv.ID, conv.UUID, uint(i))
		s.db.Create(msg)
	}

	t.Run("查询存在的对话消息（UUID）", func(t *testing.T) {
		messages, err := s.dao.GetMessagesByConversationUUID(ctx, conv.UUID, 1, 10)

		assert.NoError(t, err)
		assert.Len(t, messages, 2)
		assert.Equal(t, conv.UUID, messages[0].ConversationUUID)
	})
}

// 测试 GetMaxMessageSequence
func (s *ConversationDAOTestSuite) TestGetMaxMessageSequence() {
	t := s.T()
	ctx := s.ctx

	// 准备对话和消息
	conv := s.newTestConversation()
	s.db.Create(conv)
	// 添加3条消息（最大序号3）
	for i := 1; i <= 3; i++ {
		msg := s.newTestMessage(conv.ID, conv.UUID, uint(i))
		s.db.Create(msg)
	}

	t.Run("对话有消息（返回最大序号）", func(t *testing.T) {
		maxSeq, err := s.dao.GetMaxMessageSequence(ctx, conv.ID)

		assert.NoError(t, err)
		assert.Equal(t, uint(3), maxSeq)
	})

	t.Run("对话无消息（返回0）", func(t *testing.T) {
		newConv := s.newTestConversation()
		s.db.Create(newConv)

		maxSeq, err := s.dao.GetMaxMessageSequence(ctx, newConv.ID)

		assert.NoError(t, err)
		assert.Equal(t, uint(0), maxSeq)
	})
}

// 测试 GetMaxMessageSequenceByUUID
func (s *ConversationDAOTestSuite) TestGetMaxMessageSequenceByUUID() {
	t := s.T()
	ctx := s.ctx

	// 准备对话和消息
	conv := s.newTestConversation()
	s.db.Create(conv)
	// 添加2条消息（最大序号2）
	for i := 1; i <= 2; i++ {
		msg := s.newTestMessage(conv.ID, conv.UUID, uint(i))
		s.db.Create(msg)
	}

	t.Run("对话有消息（UUID查询）", func(t *testing.T) {
		maxSeq, err := s.dao.GetMaxMessageSequenceByUUID(ctx, conv.UUID)

		assert.NoError(t, err)
		assert.Equal(t, uint(2), maxSeq)
	})
}

// 执行测试套件
func TestConversationDAOTestSuite(t *testing.T) {
	suite.Run(t, new(ConversationDAOTestSuite))
}
