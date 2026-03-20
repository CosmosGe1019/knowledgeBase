package data_masking_util

import (
	"encoding/json"
	"fmt"
	"rustpbx-backend/internal/model"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"
)

func TestDataMasking(t *testing.T) {
	t.Run("AiSettingDataMask", func(t *testing.T) {
		now := time.Now()
		aiSetting := &model.AISetting{
			ID:          123,
			Name:        "智能助手",
			Desc:        "通用型AI助手设定",
			Personality: "友好、专业",
			CreatedAt:   now.Add(-24 * time.Hour),
			UpdatedAt:   now,
			DeletedAt:   gorm.DeletedAt{}, // 未删除状态
		}
		conversation := &model.Conversation{
			ID:        1,
			Title:     "技术讨论",
			UserID:    1001,
			SettingID: 50,
			Messages: []model.Message{
				{
					ID:             101,
					ConversationID: 1,
					Role:           0, // 用户
					Content:        "你好，请问如何实现数据脱敏？",
					Sequence:       1,
					CreatedAt:      now.Add(-10 * time.Minute),
					UpdatedAt:      now.Add(-9 * time.Minute),
				},
				{
					ID:             102,
					ConversationID: 1,
					Role:           1, // 助手
					Content:        "可以使用反射和JSON标签来实现数据脱敏...",
					Sequence:       2,
					CreatedAt:      now.Add(-5 * time.Minute),
					UpdatedAt:      now.Add(-4 * time.Minute),
				},
			},
			CreatedAt: now.Add(-1 * time.Hour),
			UpdatedAt: now,
		}

		// 原始数据
		fmt.Println("原始数据:")
		jsonData1, _ := json.MarshalIndent(aiSetting, "", "  ")

		jsonData2, _ := json.MarshalIndent(conversation, "", "  ")
		fmt.Println(string(jsonData1))
		fmt.Println(string(jsonData2))
		// 脱敏处理
		filteredData, err := FilterSensitiveFields(aiSetting)
		if err != nil {
			t.Errorf("脱敏数据失败: %v", err)
			return
		}

		// 脱敏后数据
		fmt.Println("\n脱敏后数据:")
		filteredJSON, _ := json.MarshalIndent(filteredData, "", "  ")
		fmt.Println(string(filteredJSON))

		// 验证敏感字段是否被过滤
		validateFilteredData(t, filteredJSON)

		// 直接处理JSON数据示例
		jsonStr1 := `{
			"id": 123,
			"name": "智能助手",
			"desc": "通用型AI助手设定",
			"personality": "友好、专业",
			"created_at": "2025-07-17T11:45:37.275654232+08:00",
			"updated_at": "2025-07-17T11:45:37.275654232+08:00",
			"deleted_at": null
		}`

		jsonStr2 := `{
			"id": 1,
			"title": "技术讨论",
			"user_id": 1001,
			"setting_id": 50,
			"messages": [
				{
					"id": 101,
					"conversation_id": 1,
					"role": 0,
					"content": "你好，请问如何实现数据脱敏？",
					"sequence": 1,
					"created_at": "` + now.Add(-10*time.Minute).Format(time.RFC3339) + `",
					"updated_at": "` + now.Add(-9*time.Minute).Format(time.RFC3339) + `"
				},
				{
					"id": 102,
					"conversation_id": 1,
					"role": 1,
					"content": "可以使用反射和JSON标签来实现数据脱敏...",
					"sequence": 2,
					"created_at": "` + now.Add(-5*time.Minute).Format(time.RFC3339) + `",
					"updated_at": "` + now.Add(-4*time.Minute).Format(time.RFC3339) + `"
				}
			],
			"created_at": "` + now.Add(-1*time.Hour).Format(time.RFC3339) + `",
			"updated_at": "` + now.Format(time.RFC3339) + `"
		}`
		filteredBytes1, err := FilterJSON([]byte(jsonStr1))
		filteredBytes2, err := FilterJSON([]byte(jsonStr2))
		if err != nil {
			t.Errorf("脱敏JSON数据失败: %v", err)
			return
		}

		fmt.Println("\nJSON数据脱敏后:")
		fmt.Println(string(filteredBytes1))
		fmt.Println(string(filteredBytes2))
		// 验证JSON敏感字段是否被过滤
		validateFilteredJSON(t, string(filteredBytes1))
		validateFilteredJSON(t, string(filteredBytes2))
	})
}

// 验证过滤后的数据是否符合预期
func validateFilteredData(t *testing.T, data []byte) {
	// 将数据解析为map以便检查字段
	var result map[string]interface{}
	err := json.Unmarshal(data, &result)
	if err != nil {
		t.Errorf("解析脱敏后数据失败: %v", err)
		return
	}

	// 检查敏感字段是否已被过滤
	sensitiveFields := []string{"id", "created_at", "updated_at", "deleted_at"}
	for _, field := range sensitiveFields {
		if _, exists := result[field]; exists {
			t.Errorf("敏感字段 %s 未被过滤", field)
		}
	}

	// 检查必要字段是否存在
	requiredFields := []string{"name", "desc", "personality"}
	for _, field := range requiredFields {
		if _, exists := result[field]; !exists {
			t.Errorf("必要字段 %s 被错误过滤", field)
		}
	}
}

// 验证过滤后的JSON字符串是否符合预期
func validateFilteredJSON(t *testing.T, jsonStr1 string) {
	// 简单检查敏感字段是否存在于JSON字符串中
	sensitiveFields := []string{"id", "created_at", "updated_at", "deleted_at"}
	for _, field := range sensitiveFields {
		if strings.Contains(jsonStr1, fmt.Sprintf(`"%s":`, field)) {
			t.Errorf("敏感字段 %s 存在于JSON结果中", field)
		}
	}

	// 检查必要字段是否存在
	// requiredFields := []string{"title", "user_id", "setting_id","messages","role","content","sequence"}
	// for _, field := range requiredFields {
	// 	if !strings.Contains(jsonStr1, fmt.Sprintf(`"%s":`, field)) {
	// 		t.Errorf("必要字段 %s 不存在于JSON结果中", field)
	// 	}
	// }
}
