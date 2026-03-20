package AI_setting_dao

import (
	"context"
	"errors"
	"fmt"
	"rustpbx-backend/data"
	"rustpbx-backend/internal/model"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

// 初始化测试数据库（使用内存SQLite，避免污染真实数据）
func setupTestDB(t *testing.T) {
	err := data.InitDB("file::ai_setting_test?cache=shared&_fk=1") // 内存数据库
	if err != nil {
		t.Fatalf("初始化测试数据库失败: %v", err)
	}
	// 迁移模型表（确保表结构正确）
	db := data.GetDB()
	err = db.AutoMigrate(&model.AISetting{})
	assert.NoError(t, err, "迁移AISetting表失败")
}

// 清理测试数据
func cleanupTestDB(t *testing.T) {
	db := data.GetDB()
	err := db.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&model.AISetting{}).Error
	assert.NoError(t, err, "清理测试数据失败")
}

func TestAISettingDAO_AllScenarios(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	AISettingDAO := New()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var createdSetting *model.AISetting // 用于存储创建成功的测试数据

	// 1. 测试创建AISetting（覆盖正常流程和异常场景）
	t.Run("CreateAISetting", func(t *testing.T) {
		t.Run("正常创建（必填字段完整）", func(t *testing.T) {
			aiSetting := &model.AISetting{
				Name:        "张三",
				Desc:        "测试描述",
				Personality: "机器人",
				UserID:      1, // 补充UserID（假设为必填）
			}
			created, err := AISettingDAO.CreateAISetting(ctx, aiSetting)
			assert.NoError(t, err)
			assert.NotNil(t, created)
			assert.Equal(t, aiSetting.Name, created.Name)
			assert.NotEmpty(t, created.UUID, "UUID应自动生成") // 验证BeforeCreate钩子
			createdSetting = created                      // 保存用于后续测试
			
		})

	})

	// 前置检查：确保创建成功后再进行后续测试
	// if createdSetting == nil {
	// 	t.Fatal("基础创建测试失败，无法继续后续测试")
	// }

	// 2. 测试查询AISetting（覆盖存在/不存在场景）
	t.Run("GetAISetting", func(t *testing.T) {
		t.Run("GetAISettingByID_存在", func(t *testing.T) {
			setting, err := AISettingDAO.GetAISettingByID(ctx, createdSetting.ID)
			assert.NoError(t, err)
			assert.Equal(t, createdSetting.Name, setting.Name)
			assert.Equal(t, createdSetting.UUID, setting.UUID)
		})

		t.Run("GetAISettingByID_不存在", func(t *testing.T) {
			_, err := AISettingDAO.GetAISettingByID(ctx, 99999) // 无效ID
			assert.Error(t, err)
			assert.True(t, errors.Is(err, gorm.ErrRecordNotFound) || err.Error() == "记录不存在", "错误应提示记录不存在")
		})

		t.Run("GetAISettingByUUID_存在", func(t *testing.T) {
			setting, err := AISettingDAO.GetAISettingByUUID(ctx, createdSetting.UUID)
			assert.NoError(t, err)
			assert.Equal(t, createdSetting.ID, setting.ID)
		})

		t.Run("GetAISettingByUUID_不存在", func(t *testing.T) {
			_, err := AISettingDAO.GetAISettingByUUID(ctx, "invalid-uuid-1234") // 无效UUID
			assert.Error(t, err)
			assert.True(t, errors.Is(err, gorm.ErrRecordNotFound) || err.Error() == "记录不存在")
		})
	})

	// 3. 测试更新AISetting（覆盖正常更新和异常场景）
	t.Run("UpdateAISetting", func(t *testing.T) {
		t.Run("UpdateAISettingByID_正常更新", func(t *testing.T) {
			// 先查询再更新
			setting, _ := AISettingDAO.GetAISettingByID(ctx, createdSetting.ID)
			setting.Name = "更新后的名称"
			setting.Desc = "更新后的描述"

			err := AISettingDAO.UpdateAISetting(ctx, setting)
			assert.NoError(t, err)

			// 验证更新结果
			updated, _ := AISettingDAO.GetAISettingByID(ctx, createdSetting.ID)
			assert.Equal(t, "更新后的名称", updated.Name)
			assert.Equal(t, "更新后的描述", updated.Desc)
		})

		t.Run("UpdateAISettingByID_记录不存在", func(t *testing.T) {
			invalidSetting := &model.AISetting{
				ID:   9999, // 无效ID
				Name: "无效更新",
			}
			err := AISettingDAO.UpdateAISetting(ctx, invalidSetting)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "不存在", "错误应提示记录不存在")
		})

		t.Run("UpdateAISettingByUUID_正常更新", func(t *testing.T) {
			setting, _ := AISettingDAO.GetAISettingByUUID(ctx, createdSetting.UUID)
			setting.Personality = "更新后的性格"

			err := AISettingDAO.UpdateAISettingByUUID(ctx, setting)
			assert.NoError(t, err)

			updated, _ := AISettingDAO.GetAISettingByUUID(ctx, createdSetting.UUID)
			assert.Equal(t, "更新后的性格", updated.Personality)
		})
	})

	// 4. 测试获取用户的AISetting列表（覆盖分页和空数据场景）
	t.Run("GetUserAISettings", func(t *testing.T) {
		// 先为用户创建多条数据用于分页测试
		userID := createdSetting.UserID
		for i := 0; i < 15; i++ {
			AISettingDAO.CreateAISetting(ctx, &model.AISetting{
				Name:        fmt.Sprintf("分页测试%d", i),
				UserID:      userID,
				Personality: "测试",
			})
		}

		t.Run("分页查询_正常参数", func(t *testing.T) {
			// 第1页，10条/页
			list, err := AISettingDAO.GetUserAISettings(ctx, 1, 10, userID)
			assert.NoError(t, err)
			assert.Len(t, list, 10)

			// 第2页，10条/页（剩余6条，包含初始创建的1条）
			list2, err := AISettingDAO.GetUserAISettings(ctx, 2, 10, userID)
			assert.NoError(t, err)
			assert.Len(t, list2, 6)
		})

		t.Run("分页查询_异常参数（页码<1）", func(t *testing.T) {
			// 测试页码为0或负数，应默认返回第1页
			list, err := AISettingDAO.GetUserAISettings(ctx, 0, 10, userID)
			assert.NoError(t, err)
			assert.Len(t, list, 10)
		})

		t.Run("查询无数据的用户", func(t *testing.T) {
			// 查询不存在的用户ID，应返回空列表
			list, err := AISettingDAO.GetUserAISettings(ctx, 99999, 10, 1)
			assert.NoError(t, err)
			assert.Empty(t, list)
		})
	})

	// 5. 测试删除AISetting（覆盖正常删除和异常场景）
	t.Run("DeleteAISetting", func(t *testing.T) {
		t.Run("DeleteAISettingByUUID_正常删除", func(t *testing.T) {
			err := AISettingDAO.DeleteAISettingByUUID(ctx, createdSetting.UUID)
			assert.NoError(t, err)

			// 验证删除结果
			_, err = AISettingDAO.GetAISettingByUUID(ctx, createdSetting.UUID)
			assert.Error(t, err)
		})

		t.Run("DeleteAISettingByUUID_记录不存在", func(t *testing.T) {
			err := AISettingDAO.DeleteAISettingByUUID(ctx, "invalid-uuid-1234")
			assert.Error(t, err) 
		})

		t.Run("DeleteAISetting_正常删除", func(t *testing.T) {
			// 先创建一条新记录用于测试
			tempSetting, _ := AISettingDAO.CreateAISetting(ctx, &model.AISetting{
				Name:   "临时测试",
				UserID: 1,
			})

			err := AISettingDAO.DeleteAISetting(ctx, tempSetting.ID)
			assert.NoError(t, err)

			// 验证删除
			_, err = AISettingDAO.GetAISettingByID(ctx, tempSetting.ID)
			assert.Error(t, err)
		})
	})
}
