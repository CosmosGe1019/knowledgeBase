package authservice

import (
	"errors"
	"fmt"
	"math/rand"
	"rustpbx-backend/config"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

var jwtSecret = []byte("your-secret-key")

func getJwtSecret() []byte {
	cfg := config.GetConfig()
	if cfg.Auth.JwtSecret != "" {
		return []byte(cfg.Auth.JwtSecret)
	}
	return jwtSecret
}

func SetJwtSecret(secret string) {
	jwtSecret = []byte(secret)
}

type Claims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	UUID     string `json:"uuid"`
	jwt.RegisteredClaims
}

var (
	ErrUserNotFound = errors.New("user not found")
	ErrTokenInvalid = errors.New("invalid token")
)

// TokenInfo 存储token相关信息
type TokenInfo struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	UUID     string `json:"uuid"`
	Token    string `json:"token"`
}

// ToClaims 将TokenInfo转换为Claims
func (t *TokenInfo) ToClaims() *Claims {
	return &Claims{
		UserID:   t.UserID,
		Username: t.Username,
		UUID:     t.UUID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
}

// GenerateToken 生成无状态JWT令牌
func GenerateToken(userID uint, username, role, uuid string) (string, error) {
	// 获取配置信息
	cfg := config.GetConfig()

	expireHours := time.Duration(cfg.Auth.TokenExpireHours) * time.Hour
	if expireHours == 0 {
		expireHours = 24 * time.Hour
	}

	// 创建包含用户信息的声明（claims）
	claims := Claims{
		UserID:   userID,
		Username: username,
		Role:     role,
		UUID:     uuid,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expireHours)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(getJwtSecret())
}

// ParseToken 解析JWT令牌
func ParseToken(tokenString string) (*Claims, error) {
	// 解析JWT令牌并验证其签名
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return getJwtSecret(), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

// 本地存储实现，用于管理有状态的token，确保一个用户只能在一个设备上登录
type LocalTokenStore struct {
	// 使用用户UUID作为键存储当前有效的token
	userTokens map[string]string
	// 使用token作为键存储完整的token信息
	tokenInfos map[string]*TokenInfo
	mutex      sync.RWMutex
}

var localTokenStore = &LocalTokenStore{
	userTokens: make(map[string]string),
	tokenInfos: make(map[string]*TokenInfo),
}

// GenerateStatefulToken 生成有状态token，确保一个用户只能在一个设备上登录
func GenerateStatefulToken(userID uint, username, userUUID string) (string, error) {
	// 生成唯一token
	token := generateUniqueToken()

	// 创建token信息
	tokenInfo := &TokenInfo{
		UserID:   userID,
		Username: username,
		UUID:     userUUID,
		Token:    token,
	}

	localTokenStore.mutex.Lock()
	// 如果用户已经有token，先删除旧的token信息
	if existingToken, exists := localTokenStore.userTokens[userUUID]; exists {
		delete(localTokenStore.tokenInfos, existingToken)
	}

	// 存储新的token信息
	localTokenStore.tokenInfos[token] = tokenInfo
	localTokenStore.userTokens[userUUID] = token
	localTokenStore.mutex.Unlock()

	return token, nil
}

// ValidateStatefulToken 验证有状态token
func ValidateStatefulToken(token string) (*TokenInfo, error) {
	localTokenStore.mutex.RLock()
	defer localTokenStore.mutex.RUnlock()

	// 检查token是否存在
	tokenInfo, exists := localTokenStore.tokenInfos[token]
	if !exists {
		return nil, errors.New("invalid token")
	}

	// 检查这个token是否还是该用户的当前token
	currentToken, exists := localTokenStore.userTokens[tokenInfo.UUID]
	if !exists || currentToken != token {
		// 如果不是当前token，则该token已失效
		return nil, errors.New("token expired")
	}

	return tokenInfo, nil
}

// RevokeToken 撤销指定token
func RevokeToken(token string) error {
	localTokenStore.mutex.Lock()
	defer localTokenStore.mutex.Unlock()

	// 获取token信息以获取用户UUID
	tokenInfo, exists := localTokenStore.tokenInfos[token]
	if !exists {
		return nil // token不存在，视为已撤销
	}

	userUUID := tokenInfo.UUID

	// 检查这个token是否还是该用户的当前token
	currentToken, exists := localTokenStore.userTokens[userUUID]
	if !exists || currentToken != token {
		// 如果不是当前token，则直接删除
		delete(localTokenStore.tokenInfos, token)
		return nil
	}

	// 删除token
	delete(localTokenStore.tokenInfos, token)

	// 删除用户token映射
	delete(localTokenStore.userTokens, userUUID)

	return nil
}

// RevokeUserTokens 撤销用户所有token（用于登出）
func RevokeUserTokens(userUUID string) error {
	localTokenStore.mutex.Lock()
	defer localTokenStore.mutex.Unlock()

	// 获取用户当前token
	currentToken, exists := localTokenStore.userTokens[userUUID]
	if !exists {
		return nil
	}

	// 删除token
	delete(localTokenStore.tokenInfos, currentToken)

	// 删除用户token映射
	delete(localTokenStore.userTokens, userUUID)

	return nil
}

// generateUniqueToken 生成唯一token
func generateUniqueToken() string {
	// 使用时间戳和随机数生成唯一token
	return fmt.Sprintf("%d-%d-%d", time.Now().UnixNano(), rand.Intn(100000), rand.Intn(100000))
}
