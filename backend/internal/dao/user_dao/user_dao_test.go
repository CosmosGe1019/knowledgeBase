package user_dao

import (
	"context"
	"errors"
	"fmt"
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

type UserDAOTestSuite struct {
	suite.Suite
	db      *gorm.DB
	ctx     context.Context
	service *UserDAO
}

// SetupSuite 初始化测试套件
func (s *UserDAOTestSuite) SetupSuite() {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Error),
	})
	assert.NoError(s.T(), err, "初始化内存数据库失败")
	// 迁移所有模型
	err = db.AutoMigrate(
		&model.AISetting{},
		&model.Conversation{},
		&model.Message{},
		&model.User{},
	)
	assert.NoError(s.T(), err, "迁移测试数据库模型失败")
	data.SetDB(db)
	s.db = db
	s.ctx = context.Background()
	s.service = NewUserDAO()
}

// SetupTest 在每个测试用例前执行
func (s *UserDAOTestSuite) SetupTest() {
	// 清理所有表数据
	tables := []interface{}{
		&model.User{},
		&model.Message{},
		&model.Conversation{},
		&model.AISetting{},
	}
	for _, table := range tables {
		// 使用 Unscoped() 强制删除所有记录（忽略软删除）
		if err := s.db.Unscoped().Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(table).Error; err != nil {
			s.T().Fatalf("清理表数据失败: %v", err)
		}
	}
}

// TestCreateUser 测试创建用户
func (s *UserDAOTestSuite) TestCreateUser() {
	user := &model.User{
		UUID:     uuid.New().String(),
		Name:     "test_create",
		Email:    "test_create@example.com",
		Password: "123456",
	}
	createdUser, err := s.service.CreateUser(s.ctx, user)
	assert.NoError(s.T(), err, "创建用户失败")
	assert.NotNil(s.T(), createdUser, "创建的用户为 nil")
	var saved model.User
	err = s.db.WithContext(s.ctx).First(&saved, createdUser.ID).Error
	assert.NoError(s.T(), err, "查询创建的用户失败")
	assert.Equal(s.T(), user.Name, saved.Name, "用户名不匹配")
	assert.Equal(s.T(), user.Email, saved.Email, "邮箱不匹配")
}

// TestGetUserByID 测试根据 ID 获取用户
func (s *UserDAOTestSuite) TestGetUserByID() {
    t := s.T()
    ctx := s.ctx

    // 准备测试数据
    existingUser := &model.User{
        UUID:     uuid.New().String(),
        Name:     "existing_user",
        Email:    "existing@example.com",
        Password: "password123",
    }
    s.db.Create(existingUser) // 创建正常用户

    deletedUser := &model.User{
        UUID:     uuid.New().String(),
        Name:     "deleted_user",
        Email:    "deleted@example.com",
        Password: "password123",
    }
    s.db.Create(deletedUser)
    s.db.Delete(deletedUser) // 创建并软删除用户

    // 测试用例集合
    tests := []struct {
        name        string
        inputID     uint
        expectErr   bool
        expectErrIs error // 预期的错误类型
        checkUser   func(*model.User)
    }{
        {
            name:      "查询存在的用户ID",
            inputID:   existingUser.ID,
            expectErr: false,
            checkUser: func(user *model.User) {
                assert.Equal(t, existingUser.ID, user.ID)
                assert.Equal(t, existingUser.Name, user.Name)
                assert.Equal(t, existingUser.Email, user.Email)
            },
        },
        {
            name:        "查询不存在的用户ID",
            inputID:     999999, // 确保不存在的ID
            expectErr:   true,
            expectErrIs: ErrNotFound,
        },
        {
            name:        "查询已软删除的用户ID",
            inputID:     deletedUser.ID,
            expectErr:   true,
            expectErrIs: ErrNotFound,
        },
        {
            name:        "查询ID为0（无效ID）",
            inputID:     0,
            expectErr:   true,
            expectErrIs: ErrNotFound,
        },
    }

    // 执行测试用例
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            user, err := s.service.GetUserByID(ctx, tt.inputID)

            // 验证错误
            if tt.expectErr {
                assert.Error(t, err)
                assert.True(t, errors.Is(err, tt.expectErrIs), 
                    "错误类型不匹配，预期: %v, 实际: %v", tt.expectErrIs, err)
                assert.Nil(t, user)
            } else {
                assert.NoError(t, err)
                assert.NotNil(t, user)
                tt.checkUser(user) // 验证用户信息
            }
        })
    }

    // 额外测试：数据库错误场景（模拟连接问题）
    t.Run("数据库查询失败（模拟错误）", func(t *testing.T) {
        // 替换为错误的数据库连接
        originalDB := s.service.db
        defer func() { s.service.db = originalDB }() // 恢复原始DB

        // 使用无效的数据库连接模拟错误
        badDB, err := gorm.Open(sqlite.Open("file::memory:?cache=shared&_fk=1"), &gorm.Config{})
        assert.NoError(t, err)
        // 关闭数据库连接以制造错误
        sqlDB, _ := badDB.DB()
        sqlDB.Close()
        s.service.db = badDB

        // 执行查询
        user, err := s.service.GetUserByID(ctx, existingUser.ID)
        assert.Error(t, err)
        assert.Nil(t, user)
        assert.False(t, errors.Is(err, ErrNotFound), "不应返回NotFound错误")
    })
}
// TestGetUserByUUID 测试根据 UUID 获取用户
func (s *UserDAOTestSuite) TestGetUserByUUID() {
	user := &model.User{
		UUID:     uuid.New().String(),
		Name:     "test_get_by_uuid",
		Email:    "test_get_by_uuid@example.com",
		Password: "123456",
	}
	createResult := s.db.WithContext(s.ctx).Create(user)
	assert.NoError(s.T(), createResult.Error, "创建测试用户失败")
	retrievedUser, err := s.service.GetUserByUUID(s.ctx, user.UUID)

	assert.NoError(s.T(), err, "根据 UUID 查询用户失败")
	assert.NotNil(s.T(), retrievedUser, "查询到的用户为 nil")
	assert.Equal(s.T(), user.UUID, retrievedUser.UUID, "用户 UUID 不匹配")
	assert.Equal(s.T(), user.Name, retrievedUser.Name, "用户名不匹配")
}

// TestUpdateUser 测试更新用户信息
func (s *UserDAOTestSuite) TestUpdateUser() {
	user := &model.User{
		UUID:     uuid.New().String(),
		Name:     "test_update",
		Email:    "test_update@example.com",
		Password: "123456",
	}
	createResult := s.db.WithContext(s.ctx).Create(user)
	assert.NoError(s.T(), createResult.Error, "创建测试用户失败")
	// 修改用户信息
	user.Name = "updated_username"
	user.Email = "updated@example.com"
	err := s.service.UpdateUser(s.ctx, user)
	assert.NoError(s.T(), err, "更新用户失败")
	var updatedUser model.User
	err = s.db.WithContext(s.ctx).First(&updatedUser, user.ID).Error
	assert.NoError(s.T(), err, "查询更新后的用户失败")
	assert.Equal(s.T(), user.Name, updatedUser.Name, "用户名未更新")
	assert.Equal(s.T(), user.Email, updatedUser.Email, "邮箱未更新")
}

// TestDeleteUserByID 测试根据 ID 删除用户
func (s *UserDAOTestSuite) TestDeleteUserByID() {
	user := &model.User{
		UUID:     uuid.New().String(),
		Name:     "test_delete_by_id",
		Email:    "test_delete_by_id@example.com",
		Password: "123456",
	}
	createResult := s.db.WithContext(s.ctx).Create(user)
	assert.NoError(s.T(), createResult.Error, "创建测试用户失败")
	err := s.service.DeleteUserByID(s.ctx, user.ID)
	assert.NoError(s.T(), err, "删除用户失败")
	// 验证用户已被删除
	var deletedUser model.User
	err = s.db.WithContext(s.ctx).First(&deletedUser, user.ID).Error
	assert.Error(s.T(), err, "应查询不到已删除的用户")
	assert.True(s.T(), errors.Is(err, gorm.ErrRecordNotFound), "错误类型不是记录未找到")
}

// TestDeleteUserByUUID 测试根据 UUID 删除用户
func (s *UserDAOTestSuite) TestDeleteUserByUUID() {
	user := &model.User{
		UUID:     uuid.New().String(),
		Name:     "test_delete_by_uuid",
		Email:    "test_delete_by_uuid@example.com",
		Password: "123456",
	}
	createResult := s.db.WithContext(s.ctx).Create(user)
	assert.NoError(s.T(), createResult.Error, "创建测试用户失败")
	err := s.service.DeleteUserByUUID(s.ctx, user.UUID)
	assert.NoError(s.T(), err, "删除用户失败")
	var deletedUser model.User
	err = s.db.WithContext(s.ctx).Where("uuid = ?", user.UUID).First(&deletedUser).Error
	assert.Error(s.T(), err, "应查询不到已删除的用户")
	assert.True(s.T(), errors.Is(err, gorm.ErrRecordNotFound), "错误类型不是记录未找到")
}

// TestGetAllUsers 测试获取所有用户列表
func (s *UserDAOTestSuite) TestGetAllUsers() {
	user1 := &model.User{
		UUID:      uuid.New().String(),
		Name:      "user1",
		Email:     "user1@example.com",
		Password:  "123456",
		CreatedAt: time.Now().Add(-3 * time.Hour),
		UpdatedAt: time.Now().Add(-3 * time.Hour),
	}
	user2 := &model.User{
		UUID:      uuid.New().String(),
		Name:      "user2",
		Email:     "user2@example.com",
		Password:  "123456",
		CreatedAt: time.Now().Add(-2 * time.Hour),
		UpdatedAt: time.Now().Add(-1 * time.Hour),
	}
	user3 := &model.User{
		UUID:      uuid.New().String(),
		Name:      "user3",
		Email:     "user3@example.com",
		Password:  "123456",
		CreatedAt: time.Now().Add(-1 * time.Hour),
		UpdatedAt: time.Now(),
	}
	s.db.Create(user1)
	s.db.Create(user2)
	s.db.Create(user3)

	users, err := s.service.GetAllUsers(s.ctx)
	assert.NoError(s.T(), err, "获取所有用户失败")
	assert.Len(s.T(), users, 3, "用户数量不匹配")

	assert.Equal(s.T(), "user3", users[0].Name, "排序错误，最新更新的应排首位")
	assert.Equal(s.T(), "user2", users[1].Name, "排序错误")
	assert.Equal(s.T(), "user1", users[2].Name, "排序错误")
}

func (s *UserDAOTestSuite) TestGetUserByEmail() {
	t := s.T()
	
	t.Run("查询存在的用户邮箱", func(t *testing.T) {
		// 准备测试数据
		testEmail := "existing@example.com"
		testUser := &model.User{
			UUID:     uuid.New().String(),
			Name:     "Test User",
			Email:    testEmail,
			Password: "testpass123",
		}
		s.db.Create(testUser)
		
		// 执行查询
		user, err := s.service.GetUserByEmail(s.ctx, testEmail)
		
		// 验证结果
		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, testUser.UUID, user.UUID)
		assert.Equal(t, testUser.Name, user.Name)
		assert.Equal(t, testEmail, user.Email)
	})
	
	t.Run("查询不存在的用户邮箱", func(t *testing.T) {
		// 执行查询（使用不存在的邮箱）
		user, err := s.service.GetUserByEmail(s.ctx, "nonexistent@example.com")
		
		// 验证结果
		assert.Error(t, err)
		assert.Nil(t, user)
		assert.True(t, errors.Is(err, ErrNotFound) || errors.Is(err, gorm.ErrRecordNotFound), 
			"错误类型应为记录未找到")
	})
	
	t.Run("查询已软删除的用户邮箱", func(t *testing.T) {
		// 准备测试数据并软删除
		testEmail := "deleted@example.com"
		testUser := &model.User{
			UUID:     uuid.New().String(),
			Name:     "Deleted User",
			Email:    testEmail,
			Password: "testpass123",
		}
		s.db.Create(testUser)
		s.db.Delete(testUser) // 软删除
		
		// 执行查询
		user, err := s.service.GetUserByEmail(s.ctx, testEmail)
		
		// 验证结果（默认查询应无法找到）
		assert.Error(t, err)
		assert.Nil(t, user)
	})
}
// TestUpdateUserByUUID 测试通过UUID更新用户信息
// TestUpdateUserByUUID 测试通过UUID更新用户信息
func (s *UserDAOTestSuite) TestUpdateUserByUUID() {
	t := s.T()
	ctx := s.ctx

	// 生成唯一标识符，确保邮箱不重复
	uniqueID := uuid.New().String()[:8] // 取UUID前8位作为唯一标识
	originalEmail := fmt.Sprintf("original-%s@example.com", uniqueID)
	updatedEmail := fmt.Sprintf("updated-%s@example.com", uniqueID)
	conflictEmail := fmt.Sprintf("conflict-%s@example.com", uniqueID)

	// 准备基础测试数据（使用唯一邮箱）
	originalUser := &model.User{
		UUID:     uuid.New().String(),
		Name:     "原始名称",
		Email:    originalEmail, // 唯一邮箱
		Password: "原始密码",

	}
	s.db.Create(originalUser)

	t.Run("正常更新：全字段更新", func(t *testing.T) {
		// 构造更新数据（使用唯一的目标邮箱）
		updateUser := &model.User{
			UUID:     originalUser.UUID,
			Name:     "更新后的名称",
			Email:    updatedEmail, // 动态生成的唯一邮箱，无冲突
			Password: "更新后的密码",
		
		}

		// 执行更新
		err := s.service.UpdateUserByUUID(ctx, updateUser)
		assert.NoError(t, err, "全字段更新应成功")

		// 验证结果
		var updated model.User
		s.db.Where("uuid = ?", originalUser.UUID).First(&updated)
		assert.Equal(t, "更新后的名称", updated.Name)
		assert.Equal(t, updatedEmail, updated.Email) // 验证唯一邮箱
		assert.Equal(t, "更新后的密码", updated.Password)
		
	})

	t.Run("正常更新：部分字段更新", func(t *testing.T) {
		updateUser := &model.User{
			UUID: originalUser.UUID,
			Name: "部分更新名称",
			
			// 不更新邮箱，保持上一步的updatedEmail
		}

		err := s.service.UpdateUserByUUID(ctx, updateUser)
		assert.NoError(t, err, "部分字段更新应成功")

		var updated model.User
		s.db.Where("uuid = ?", originalUser.UUID).First(&updated)
		assert.Equal(t, "部分更新名称", updated.Name)
	
		assert.Equal(t, updatedEmail, updated.Email) // 验证邮箱未变
	})

	t.Run("异常更新：UUID为空", func(t *testing.T) {
		updateUser := &model.User{Name: "无UUID的用户"}
		err := s.service.UpdateUserByUUID(ctx, updateUser)
		assert.ErrorIs(t, err, ErrNotFound, "UUID为空应返回ErrNotFound")
	})

	t.Run("异常更新：UUID不存在", func(t *testing.T) {
		updateUser := &model.User{
			UUID: "non-existent-uuid-123",
			Name: "不存在的用户",
		}
		err := s.service.UpdateUserByUUID(ctx, updateUser)
		assert.NoError(t, err, "更新不存在的UUID不应报错（GORM特性）")
	})

	t.Run("异常更新：更新导致唯一键冲突", func(t *testing.T) {
		// 创建冲突用户（使用唯一的冲突邮箱）
		conflictUser := &model.User{
			UUID:  uuid.New().String(),
			Email: conflictEmail, // 唯一冲突邮箱
			Name:  "冲突用户",
		}
		s.db.Create(conflictUser)

		// 尝试更新为冲突邮箱
		updateUser := &model.User{
			UUID:  originalUser.UUID,
			Email: conflictEmail, // 触发唯一约束
		}

		err := s.service.UpdateUserByUUID(ctx, updateUser)
		assert.Error(t, err, "唯一键冲突应返回错误")
		assert.Contains(t, err.Error(), "UNIQUE constraint failed", "错误信息应包含约束冲突")
	})
}

func TestUserDAOSuite(t *testing.T) {
	suite.Run(t, new(UserDAOTestSuite))
}
