package authservice

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/stretchr/testify/assert"
)

func TestGenerateAndParseTokenWithUUID(t *testing.T) {
	// 初始化 JWT 密钥（测试用）
	SetJwtSecret("test-secret-key")

	// 测试数据（新增 uuid 字段）
	userID := uint(123)
	username := "testuser"
	role := "user"
	uuid := "unique-user-uuid-123" // 模拟用户 UUID

	// 生成 Token（传入 uuid）
	token, err := GenerateToken(userID, username, role, uuid)
	assert.NoError(t, err, "生成 Token 应成功")
	assert.NotEmpty(t, token, "生成的 Token 不应为空")

	// 解析 Token
	claims, err := ParseToken(token)
	assert.NoError(t, err, "解析 Token 应成功")
	assert.NotNil(t, claims, "解析后的 Claims 不应为 nil")

	// 验证 Claims 数据（新增 uuid 校验）
	assert.Equal(t, userID, claims.UserID, "UserID 不匹配")
	assert.Equal(t, username, claims.Username, "Username 不匹配")
	assert.Equal(t, role, claims.Role, "Role 不匹配")
	assert.Equal(t, uuid, claims.UUID, "UUID 不匹配") // 新增 UUID 校验

	// 验证过期时间
	assert.True(t, claims.ExpiresAt.Time.After(time.Now()), "Token 应未过期")
}

func TestParseInvalidToken(t *testing.T) {
	// 初始化 JWT 密钥（测试用）
	SetJwtSecret("test-secret-key")

	// 测试无效 Token
	invalidToken := "invalid.token.string"
	claims, err := ParseToken(invalidToken)
	assert.Error(t, err, "解析无效 Token 应返回错误")
	assert.Nil(t, claims, "无效 Token 的 Claims 应为 nil")

	// 测试过期 Token（含 uuid 场景）
	expiredClaims := &Claims{
		UserID:   1,
		Username: "expired",
		Role:     "user",
		UUID:     "expired-uuid", // 模拟过期用户 UUID
	}
	expiredClaims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-1 * time.Hour))

	expiredToken := jwt.NewWithClaims(jwt.SigningMethodHS256, expiredClaims)
	expiredTokenString, _ := expiredToken.SignedString(jwtSecret)

	claims, err = ParseToken(expiredTokenString)
	assert.Error(t, err, "解析过期 Token 应返回错误")
	assert.Nil(t, claims, "过期 Token 的 Claims 应为 nil")
}

func TestGenerateStatefulToken(t *testing.T) {
	// 测试数据
	userID := uint(123)
	username := "testuser"
	uuid := "unique-user-uuid-123"

	// 生成有状态 Token
	token, err := GenerateStatefulToken(userID, username, uuid)
	assert.NoError(t, err, "生成有状态 Token 应成功")
	assert.NotEmpty(t, token, "生成的 Token 不应为空")
}

func TestValidateStatefulToken(t *testing.T) {
	// 测试数据
	userID := uint(456)
	username := "testuser2"
	uuid := "unique-user-uuid-456"

	// 生成有状态 Token
	token, err := GenerateStatefulToken(userID, username, uuid)
	assert.NoError(t, err, "生成有状态 Token 应成功")

	// 验证 Token
	tokenInfo, err := ValidateStatefulToken(token)
	assert.NoError(t, err, "验证 Token 应成功")
	assert.NotNil(t, tokenInfo, "TokenInfo 不应为 nil")

	// 验证 TokenInfo 数据
	assert.Equal(t, userID, tokenInfo.UserID, "UserID 不匹配")
	assert.Equal(t, username, tokenInfo.Username, "Username 不匹配")
	assert.Equal(t, uuid, tokenInfo.UUID, "UUID 不匹配")
	assert.Equal(t, token, tokenInfo.Token, "Token 不匹配")
}

func TestValidateInvalidStatefulToken(t *testing.T) {
	// 测试无效 Token
	invalidToken := "invalid-stateful-token"
	tokenInfo, err := ValidateStatefulToken(invalidToken)
	assert.Error(t, err, "验证无效 Token 应返回错误")
	assert.Nil(t, tokenInfo, "无效 Token 的 TokenInfo 应为 nil")
}

func TestSingleUserMultipleLogin(t *testing.T) {
	// 测试同一用户多次登录的场景
	userID := uint(789)
	username := "testuser3"
	uuid := "unique-user-uuid-789"

	// 第一次登录
	token1, err := GenerateStatefulToken(userID, username, uuid)
	assert.NoError(t, err, "第一次登录应成功")

	// 验证第一个 Token 有效
	tokenInfo1, err := ValidateStatefulToken(token1)
	assert.NoError(t, err, "第一个 Token 应有效")
	assert.Equal(t, token1, tokenInfo1.Token, "应返回第一个 Token 的信息")

	// 增加短暂延迟，确保时间戳不同
	time.Sleep(1 * time.Millisecond)

	// 第二次登录（同一用户）
	token2, err := GenerateStatefulToken(userID, username, uuid)
	assert.NoError(t, err, "第二次登录应成功")
	assert.NotEqual(t, token1, token2, "两次生成的 Token 应不同")

	// 验证第二个 Token 有效
	tokenInfo2, err := ValidateStatefulToken(token2)
	assert.NoError(t, err, "第二个 Token 应有效")
	assert.Equal(t, token2, tokenInfo2.Token, "应返回第二个 Token 的信息")

	// 验证第一个 Token 已失效
	tokenInfo1, err = ValidateStatefulToken(token1)
	assert.Error(t, err, "第一个 Token 应已失效")
	assert.Nil(t, tokenInfo1, "失效 Token 的 TokenInfo 应为 nil")
}

func TestRevokeToken(t *testing.T) {
	// 测试数据
	userID := uint(999)
	username := "testuser4"
	uuid := "unique-user-uuid-999"

	// 生成 Token
	token, err := GenerateStatefulToken(userID, username, uuid)
	assert.NoError(t, err, "生成 Token 应成功")

	// 验证 Token 有效
	_, err = ValidateStatefulToken(token)
	assert.NoError(t, err, "Token 应有效")

	// 撤销 Token
	err = RevokeToken(token)
	assert.NoError(t, err, "撤销 Token 应成功")

	// 验证 Token 已失效
	_, err = ValidateStatefulToken(token)
	assert.Error(t, err, "Token 应已失效")
}

func TestRevokeUserTokens(t *testing.T) {
	// 测试数据
	userID := uint(111)
	username := "testuser5"
	uuid := "unique-user-uuid-111"

	// 生成 Token
	token, err := GenerateStatefulToken(userID, username, uuid)
	assert.NoError(t, err, "生成 Token 应成功")

	// 验证 Token 有效
	_, err = ValidateStatefulToken(token)
	assert.NoError(t, err, "Token 应有效")

	// 撤销用户所有 Token
	err = RevokeUserTokens(uuid)
	assert.NoError(t, err, "撤销用户 Token 应成功")

	// 验证 Token 已失效
	_, err = ValidateStatefulToken(token)
	assert.Error(t, err, "Token 应已失效")
}
