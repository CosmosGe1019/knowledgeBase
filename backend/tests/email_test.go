package main

import (
	"os"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"rustpbx-backend/internal/service/email_service"
	"rustpbx-backend/pkg/log"
)

// 全局初始化：创建仅占位的日志实例，不输出任何内容
func init() {
	// 1. 输出到空设备（不同系统自动适配）
	// os.DevNull在Windows上是"NUL"，在Linux/macOS上是"/dev/null"
	nullWriter := zapcore.AddSync(os.Stdout)

	// 2. 配置最高日志级别（仅panic及以上才可能输出，实际因输出到空设备而无内容）
	highLevel := zap.NewAtomicLevelAt(zapcore.PanicLevel)

	// 3. 简化编码器（不影响，因为不会实际输出）
	encoder := zapcore.NewJSONEncoder(zapcore.EncoderConfig{
		MessageKey: "msg",
		LevelKey:   "level",
		TimeKey:    "time",
	})

	// 4. 创建核心并构建日志实例
	core := zapcore.NewCore(encoder, nullWriter, highLevel)
	logger := zap.New(core,
		zap.WithCaller(false),                     // 禁用调用者信息，提高性能
		zap.WithFatalHook(zapcore.WriteThenPanic), // 保持Fatal行为但输出到空设备
	)

	// 赋值给全局日志，确保非空
	log.Logger = logger
}

// TestNewVerificationCodeManager 测试管理器初始化
func TestNewVerificationCodeManager(t *testing.T) {
	testConfig := email_service.EmailConfig{
		Host:     "smtp.qq.com",
		Port:     465,
		Username: "test@example.com",
		Password: "test-auth",
	}

	manager := email_service.NewVerificationCodeManager(testConfig)
	if manager == nil {
		t.Fatal("NewVerificationCodeManager 返回 nil，初始化失败")
	}
}

// TestGenerateAndSendCode_Indirect 间接测试验证码生成和存储
func TestGenerateAndSendCode_Indirect(t *testing.T) {
	testConfig := email_service.EmailConfig{
		Host:     "smtp.qq.com",
		Port:     465,
		Username: "test@example.com",
		Password: "test-auth",
	}
	manager := email_service.NewVerificationCodeManager(testConfig)
	testEmail := "test_generate@example.com"

	// 测试1：生成验证码（通过公共方法）
	err := manager.GenerateAndSendCode(testEmail, 6, 5*time.Minute, 1)
	if err != nil {
		t.Logf("邮件发送可能失败（忽略，重点验证生成逻辑）: %v", err)
	}

	// 验证：使用错误验证码应失败
	if manager.VerifyCode(testEmail, "000000") {
		t.Error("错误验证码验证通过，不符合预期")
	}

	// 测试2：重新生成验证码并验证存储逻辑
	err = manager.GenerateAndSendCode(testEmail, 6, 5*time.Minute, 1*time.Minute)
	if err != nil {
		t.Logf("再次发送失败（忽略）: %v", err)
	}

	// 注意：无法直接获取生成的验证码，通过以下逻辑间接验证：
	// 1. 生成新验证码后，旧验证码应失效
	// 2. 新验证码验证时，若输入错误应返回false（证明存在有效验证码）
	if manager.VerifyCode(testEmail, "999999") {
		t.Error("第二次生成后，错误验证码验证通过，存储逻辑异常")
	}
}

// TestVerifyCode VerifyCode方法测试验证逻辑
func TestVerifyCode(t *testing.T) {
	testConfig := email_service.EmailConfig{
		Host:     "smtp.qq.com",
		Port:     465,
		Username: "test@example.com",
		Password: "test-auth",
	}
	manager := email_service.NewVerificationCodeManager(testConfig)
	testEmail := "test_verify@example.com"

	// 生成一个验证码
	_ = manager.GenerateAndSendCode(testEmail, 6, 5*time.Minute, 1*time.Minute)

	// 测试用例：所有输入均为外部可控参数
	tests := []struct {
		name     string
		email    string
		code     string
		expected bool
	}{
		{"空邮箱", "", "123456", false},
		{"空验证码", testEmail, "", false},
		{"错误长度验证码", testEmail, "12345", false},
		{"错误邮箱", "wrong@example.com", "123456", false},
		// 注意：无法测试"正确验证码"，因为无法直接获取生成的code
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := manager.VerifyCode(tt.email, tt.code)
			if result != tt.expected {
				t.Errorf("验证结果错误: 期望 %v, 实际 %v", tt.expected, result)
			}
		})
	}
}

// TestVerifyCode_Expired 间接测试过期逻辑
func TestVerifyCode_Expired(t *testing.T) {
	testConfig := email_service.EmailConfig{
		Host:     "smtp.qq.com",
		Port:     465,
		Username: "test@example.com",
		Password: "test-auth",
	}
	manager := email_service.NewVerificationCodeManager(testConfig)
	testEmail := "test_expire@example.com"

	// 生成一个1秒后过期的验证码
	_ = manager.GenerateAndSendCode(testEmail, 6, 1*time.Second, 1*time.Minute)

	// 等待过期
	time.Sleep(1500 * time.Millisecond)

	// 验证：此时任何验证码都应失败（包括可能的正确值）
	if manager.VerifyCode(testEmail, "123456") {
		t.Error("过期后验证码仍验证通过，过期逻辑失效")
	}

	// 重新生成并验证新验证码有效
	_ = manager.GenerateAndSendCode(testEmail, 6, 5*time.Minute, 1*time.Minute)
	if manager.VerifyCode(testEmail, "123456") {
		t.Error("新生成的验证码不应通过错误值验证")
	}
}

// TestConcurrentAccess 测试并发安全性（仅用公共方法）
func TestConcurrentAccess(t *testing.T) {
	testConfig := email_service.EmailConfig{
		Host:     "smtp.qq.com",
		Port:     465,
		Username: "test@example.com",
		Password: "test-auth",
	}
	manager := email_service.NewVerificationCodeManager(testConfig)
	testEmail := "test_concurrent@example.com"
	var wg sync.WaitGroup
	const goroutineCount = 100

	// 并发生成和验证
	for i := 0; i < goroutineCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// 交替执行生成和验证（公共方法）
			_ = manager.GenerateAndSendCode(testEmail, 6, 5*time.Minute, 1*time.Minute)
			manager.VerifyCode(testEmail, "123456")
		}()
	}

	wg.Wait()
	t.Log("并发测试完成，无panic即表示锁机制有效")
}

// TestGenerateAndSendCodeInterval 测试验证码发送间隔限制
// 测试使用终端命令，限定测试时长 go test -timeout 2m -run ^TestGenerateAndSendCodeInterval$ rustpbx-backend/tests(等一分钟)
func TestGenerateAndSendCodeInterval(t *testing.T) {
	// 初始化验证码管理器（测试配置）
	emailConfig := email_service.EmailConfig{
		Host:     "smtp.qq.com",
		Port:     465,
		Username: "3658492785@qq.com",
		Password: "sfqdfxbczveqcijc",
	}
	codeManager := email_service.NewVerificationCodeManager(emailConfig)

	testEmail := "3250584609@qq.com"
	codeLength := 6
	codeDuration := 5 * time.Minute // 验证码有效期仍为5分钟
	interval := 60 * time.Second    // 测试用的发送间隔（临时改为60秒）

	// 第一次发送（成功）
	err := codeManager.GenerateAndSendCode(testEmail, codeLength, codeDuration, 1*time.Minute)
	assert.NoError(t, err, "第一次发送应成功")

	// 立即第二次发送（失败，未到间隔）
	err = codeManager.GenerateAndSendCode(testEmail, codeLength, codeDuration, 1*time.Minute)
	assert.Error(t, err, "未到间隔时间，第二次发送应失败")

	// 等待10秒（而非1分钟）
	time.Sleep(interval)

	// 第三次发送（成功，间隔已到）
	err = codeManager.GenerateAndSendCode(testEmail, codeLength, codeDuration, 1*time.Minute)
	assert.NoError(t, err, "间隔10秒后，第三次发送应成功")
}
