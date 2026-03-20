package email_service

import (
	"crypto/rand"
	"crypto/tls"
	"fmt"
	"go.uber.org/zap"
	"math/big"
	"net/smtp"
	"rustpbx-backend/config"
	"rustpbx-backend/pkg/log"
	"strings"
	"sync"
	"time"
)

// EmailConfig 存储SMTP服务器的配置信息
type EmailConfig struct {
	Host     string // SMTP服务器地址
	Port     int    // SMTP服务器端口
	Username string // 发件人邮箱
	Password string // 发件人邮箱授权码
}

// VerificationCode 表示一个验证码及其相关信息
type VerificationCode struct {
	Code      string    // 验证码
	ExpiresAt time.Time // 过期时间
	RequestAt time.Time // 请求时间，用于精确倒计时
}

// VerificationCodeManager 管理验证码的生成、存储和验证
type VerificationCodeManager struct {
	codes       map[string]VerificationCode // 存储邮箱对应的验证码
	mu          sync.RWMutex                // 读写锁保护并发访问
	emailConfig EmailConfig                 // SMTP配置
}

var CodeManager *VerificationCodeManager

// NewVerificationCodeManager 创建一个新的验证码管理器
func NewVerificationCodeManager(emailConfig EmailConfig) *VerificationCodeManager {
	m := &VerificationCodeManager{
		codes:       make(map[string]VerificationCode),
		emailConfig: emailConfig,
	}
	// 启动定期清理goroutine
	go m.cleanExpiredCodes()
	return m
}

// GenerateAndSendCode 生成验证码并发送邮件，添加重复请求检查
func (m *VerificationCodeManager) GenerateAndSendCode(email string, length int, duration time.Duration, finallTime time.Duration) error {
	m.mu.RLock()
	existingCode, exists := m.codes[email]
	m.mu.RUnlock()

	// 检查是否已有未过期的验证码
	if exists && time.Now().Before(existingCode.ExpiresAt) {
		// 使用time.Until替代t.Sub(time.Now())
		return fmt.Errorf("验证码已发送，请在%v后重试", time.Until(existingCode.ExpiresAt))
	}

	// 生成随机验证码
	code := m.generateCode(email, length, duration, finallTime)
	log.Logger.Info("生成验证码成功", zap.String("email", email), zap.String("code", code))

	// 发送验证码邮件
	return SendVerificationEmail(m.emailConfig, email, code)
}

// VerifyCode 验证验证码是否正确且未过期
func (m *VerificationCodeManager) VerifyCode(email, code string) bool {
	m.mu.RLock()
	storedCode, exists := m.codes[email]
	m.mu.RUnlock()

	if !exists {
		return false
	}

	// 检查验证码是否过期
	if time.Now().After(storedCode.ExpiresAt) {
		// 升级为写锁删除过期条目
		m.mu.Lock()
		delete(m.codes, email)
		m.mu.Unlock()
		return false
	}

	return storedCode.Code == code
}

// 生成随机验证码（内部方法）
func (m *VerificationCodeManager) generateCode(email string, length int, duration time.Duration, finallTime time.Duration) string {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 生成随机验证码
	code := generateRandomCode(length)
	now := time.Now()

	// 存储验证码及其过期时间和请求时间
	m.codes[email] = VerificationCode{
		Code:      code,
		ExpiresAt: now.Add(finallTime),
		RequestAt: now,
	}

	return code
}

// generateRandomCode 生成指定长度的随机数字验证码
func generateRandomCode(length int) string {
	var code strings.Builder

	for i := 0; i < length; i++ {
		// 生成0-9之间的随机数
		n, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			log.Logger.Info("生成随机数失败")
		}
		code.WriteString(fmt.Sprintf("%d", n.Int64()))
	}

	return code.String()
}

// cleanExpiredCodes 定期清理过期的验证码
func (m *VerificationCodeManager) cleanExpiredCodes() {
	// 每5分钟执行一次清理（可根据业务调整）
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		m.mu.Lock() // 写锁保护map修改
		now := time.Now()
		for email, code := range m.codes {
			if now.After(code.ExpiresAt) {
				delete(m.codes, email)
			}
		}
		m.mu.Unlock()
	}
}

// SendVerificationEmail 发送验证码邮件
func SendVerificationEmail(config EmailConfig, to, code string) error {
	subject := "您的验证码"

	// 使用邮件友好的HTML模板
	body := fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>验证码邮件</title>
    <style>
        .container { max-width: 600px; margin: 0 auto; border-radius: 8px; overflow: hidden; box-shadow: 0 2px 10px rgba(0,0,0,0.05); }
        .header { background-color: #2563EB; color: white; padding: 20px; text-align: center; }
        .content { padding: 20px; }
        .code-box { background-color: #E0EDFF; border-radius: 6px; padding: 15px; text-align: center; margin: 20px 0; }
        .code { font-size: 28px; font-weight: bold; color: #2563EB; letter-spacing: 4px; }
        .info { background-color: #FFF6CC; border-radius: 6px; padding: 10px; margin: 20px 0; }
        .footer { background-color: #F3F4F6; padding: 10px; text-align: center; font-size: 12px; color: #6B7280; }
    </style>
</head>
<body style="background-color: #F9FAFB; font-family: Arial, sans-serif; padding: 20px;">
    <div class="container" style="background-color: white; border-radius: 8px; box-shadow: 0 2px 10px rgba(0,0,0,0.05);">
        <div class="header">
            <h2 style="margin: 0; font-size: 20px;">安全验证</h2>
            <p style="margin: 5px 0 0 0; font-size: 14px; color: #E0EDFF;">保护您的账户安全</p >
        </div>
        
        <div class="content">
            <p style="margin: 0 0 10px 0;">尊敬的用户，您好：</p >
            <p style="margin: 0 0 20px 0;">您正在进行身份验证，请使用下方的验证码完成操作。</p >
            
            <div class="code-box">
                <p style="margin: 0 0 10px 0; font-size: 14px; color: #3B82F6;">您的验证码</p >
                <div class="code">%s</div>
            </div>
            
            <div class="info" style="display: flex; align-items: start;">
                <i class="fa fa-clock-o" style="margin-right: 10px; color: #F59E0B; margin-top: 2px;"></i>
                <p style="margin: 0; font-size: 14px; color: #6B7280;">该验证码5分钟内有效，请及时使用。如非本人操作，请忽略此邮件。</p >
            </div>
        </div>
        
        <div class="footer">
            <p style="margin: 0;">© 2025 保留所有权利</p >
            <p style="margin: 5px 0 0 0;">此邮件为系统自动发送，请勿回复</p >
        </div>
    </div>
</body>
</html>`, code)

	message := fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/html; charset=UTF-8\r\n\r\n"+
			"%s",
		config.Username, to, subject, body)

	// 连接到SMTP服务器
	smtpAddr := fmt.Sprintf("%s:%d", config.Host, config.Port)
	auth := smtp.PlainAuth("", config.Username, config.Password, config.Host)

	// 创建TLS连接（改进安全性）
	tlsConfig := &tls.Config{
		ServerName: config.Host,
		// 生产环境建议通过RootCAs配置证书，而不是跳过验证
		// InsecureSkipVerify: true,
	}

	conn, err := tls.Dial("tcp", smtpAddr, tlsConfig)
	if err != nil {
		return fmt.Errorf("连接SMTP服务器失败: %v", err)
	}

	client, err := smtp.NewClient(conn, config.Host)
	if err != nil {
		return fmt.Errorf("创建SMTP客户端失败: %v", err)
	}
	defer client.Quit()

	// 进行身份验证
	if err = client.Auth(auth); err != nil {
		return fmt.Errorf("SMTP身份验证失败: %v", err)
	}

	// 设置发件人和收件人
	if err = client.Mail(config.Username); err != nil {
		return fmt.Errorf("设置发件人失败: %v", err)
	}

	if err = client.Rcpt(to); err != nil {
		return fmt.Errorf("设置收件人失败: %v", err)
	}

	// 发送邮件内容
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("开始发送数据失败: %v", err)
	}

	_, err = w.Write([]byte(message))
	if err != nil {
		return fmt.Errorf("写入邮件内容失败: %v", err)
	}

	err = w.Close()
	if err != nil {
		return fmt.Errorf("关闭数据写入失败: %v", err)
	}

	return nil
}

func Init() {
	emailConfig := EmailConfig{
		Host:     config.GetConfig().Email.Host,
		Port:     config.GetConfig().Email.Port,
		Username: config.GetConfig().Email.Username,
		Password: config.GetConfig().Email.Password,
	}

	CodeManager = NewVerificationCodeManager(emailConfig)
	log.Logger.Info("验证码管理器初始化完成。")
}

func GetManager() *VerificationCodeManager {
	if CodeManager == nil {
		Init()
	}
	return CodeManager
}
