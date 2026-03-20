package config

import (
	"fmt"
	"github.com/spf13/viper"
)

type TomlConfig struct {
	AppName    string
	Port       string
	Log        LogConfig
	StaticPath PathConfig
	DB         DBConfig
	Rustpbx    RustpbxConfig
	Llm        LlmConfig
	Vad        VadConfig
	Asr        AsrConfig
	Tts        TtsConfig
	Auth       AuthConfig
	ServerPool ServerPoolConfig
	Weather    WeatherConfig
	Email      EmailConfig
	Pinecone   PineconeConfig
}

// LogConfig 日志保存地址
type LogConfig struct {
	Path  string
	Level string
}

// PathConfig 相关地址信息，例如静态文件地址
type PathConfig struct {
	FilePath string
}

type DBConfig struct {
	Path string
}

type RustpbxConfig struct {
	Endpoint string
}

type LlmConfig struct {
	OpenAiKey      string
	OpenAiEndpoint string
	OpenAiModel    string
}

type VadConfig struct {
	Model     string
	Endpoint  string
	SecretKey string
}

type AsrConfig struct {
	AppID     string
	SecretID  string
	SecretKey string
	Provider  string
	Endpoint  string
	ModelType string
}

type TtsConfig struct {
	AppID     string
	SecretID  string
	SecretKey string
	Provider  string
	Endpoint  string
	ModelType string
	Speaker   string
}

type AuthConfig struct {
	JwtSecret            string
	TokenExpireHours     int
	RememberMeExpireDays int
}

type ServerPoolConfig struct {
	WorkerCount        int
	QueueCount         int
	MinWorkersPerQueue int
	MaxWorkersPerQueue int
}

type WeatherConfig struct {
	WeatherApiKey string
}

type EmailConfig struct {
	Host     string // SMTP服务器地址
	Port     int    // SMTP服务器端口
	Username string // 发件人邮箱
	Password string // 发件人邮箱授权码
}

var c TomlConfig

type PineconeConfig struct {
	ApiKey         string // Pinecone API密钥
	IndexName      string
	IndexRegion    string  // Pinecone索引所在区域
	IndexModel     string  // Pinecone索引模型名称
	ScoreThreshold float32 // 最低相似度阈值
	TopK           int32
}

func init() {
	// 设置文件名
	viper.SetConfigName("config")
	// 设置文件类型
	viper.SetConfigType("toml")
	// 设置文件路径，可以多个viper会根据设置顺序依次查找
	viper.AddConfigPath(".")
	viper.AddConfigPath("../")
	viper.AddConfigPath("../../")
	viper.AddConfigPath("../../..")
	viper.AutomaticEnv()
	err := viper.ReadInConfig()
	if err != nil {
		panic(fmt.Errorf("fatal error config file: %s", err))
	}

	viper.Unmarshal(&c)
}
func GetConfig() TomlConfig {
	return c
}
