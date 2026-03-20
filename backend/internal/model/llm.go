package model

import (
	"context"
	"sync"

	"github.com/sashabaranov/go-openai"
	"github.com/sirupsen/logrus"
)

// LLMHandler 处理LLM相关操作
type LLMHandler struct {
	Client      *openai.Client
	SystemMsg   string
	Mutex       sync.Mutex
	Logger      *logrus.Logger
	Ctx         context.Context
	Messages    []openai.ChatCompletionMessage
	HangupChan  chan struct{}
	InterruptCh chan struct{}
}

// 定义普通查询请求结构
type LLMQueryRequest struct {
	Model string `json:"model" binding:"omitempty"` // 可选，默认使用 gpt-4o
	Text  string `json:"text" binding:"required"`   // 必选，用户输入文本
}

// 定义普通查询响应结构
type LLMQueryResponse struct {
	Content  string `json:"content"`   // LLM 响应内容
	ErrorMsg string `json:"error_msg"` // 错误信息（非空表示失败）
}

// 定义LLM新对话响应结构
type LLMResetResponse struct {
	Msg string `json:"message"`
}

type LLMSetting struct {
	PromptText       string   `json:"prompt_text"`
	PromptUuid       string   `json:"prompt_uuid"`
	NamespaceUuid    []string `json:"namespace_uuid"` // 命名空间
	ConversationUuid string   `json:"conversation_uuid"`
}

type LlmConv struct {
	PlayId   string `json:"play_id"`
	Type     string `json:"type"`
	Role     uint   `json:"role"`
	Content  string `json:"content"`
	Sequence uint   `json:"sequence"` // 消息序号
}
