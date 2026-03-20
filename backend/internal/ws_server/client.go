package ws_server

import (
	"context"
	"encoding/json"
	stdErrors "errors"
	"fmt"
	"io"
	"net"
	"rustpbx-backend/config"
	"rustpbx-backend/internal/dao/AI_setting_dao"
	"rustpbx-backend/internal/dao/conversation_dao"
	"rustpbx-backend/internal/dao/text_dao"
	"rustpbx-backend/internal/model"
	"rustpbx-backend/internal/service/llm_service"
	"rustpbx-backend/internal/service/rustpbx_service"
	"rustpbx-backend/pkg/log"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

func isNormalWsClose(err error) bool {
	if err == nil {
		return false
	}
	if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway, websocket.CloseNoStatusReceived) {
		return true
	}
	if stdErrors.Is(err, io.EOF) || stdErrors.Is(err, net.ErrClosed) {
		return true
	}
	if strings.Contains(err.Error(), "use of closed network connection") {
		return true
	}
	return false
}

type Client struct {
	Conv          *model.Conversation
	UserID        uint
	Conn          *websocket.Conn
	MsgHandler    map[string]func(args ...interface{}) error
	Mutex         sync.Mutex
	LlmSetting    *model.LLMSetting // ai 设定
	LlmHandler    *llm_service.LLMHandler
	rustpbxClient *rustpbx_service.Client
	AnswerChan    chan rustpbx_service.AnswerEvent // 用于接收webrtc的answer
	IsClose       bool                             // 连接状态 true: 关闭, false: 连接中
	OpenAsr       bool                             // 是否开启asr
	OpenTts       bool                             // 是否开启tts
	MsgCount      uint
}

var FrontConn *Client

func InitClient(ws *websocket.Conn, c *gin.Context) {
	FrontConn = &Client{
		Conv:          nil,
		UserID:        c.GetUint("user_id"),
		Conn:          ws,
		Mutex:         sync.Mutex{},
		MsgHandler:    nil,
		LlmSetting:    nil,
		LlmHandler:    nil,
		rustpbxClient: nil,
		AnswerChan:    make(chan rustpbx_service.AnswerEvent, 1),
		IsClose:       false,
		OpenAsr:       false,
		OpenTts:       false,
		MsgCount:      0,
	}

	FrontConn.MsgHandler = map[string]func(args ...interface{}) error{
		"text":         FrontConn.TextHandler,
		"number":       FrontConn.NumberHandler,
		"ping":         FrontConn.PingHandler,
		"stop":         FrontConn.StopHandler,
		"webrtc-offer": FrontConn.WebrtcOfferHandler,
		"img":          FrontConn.ImgHandler,
		"web-search":   FrontConn.WebSearchHandler,
	}

	go FrontConn.Read()
}

func (c *Client) IsClosed() bool {
	c.Mutex.Lock()
	defer c.Mutex.Unlock()
	return c.IsClose
}

func (c *Client) Close() error {
	c.Mutex.Lock()
	defer c.Mutex.Unlock()
	if c.IsClose {
		return nil
	}
	c.IsClose = true
	return c.Conn.Close()
}

func (c *Client) Read() {
	const defaultPrompt = "你是一个AI助手，帮助用户回答问题。我将和你进行实时对话，你的回答不能超过100个字符。"

	defer c.Close()

	var settingMsg model.WsMessage
	err := c.Conn.ReadJSON(&settingMsg)
	if err != nil {
		if isNormalWsClose(err) {
			return
		}
		log.Logger.Error("ReadSettingJsonError", zap.Any("ReadSettingJsonError", err))
		return
	}

	// 设置ai的system prompt
	if settingMsg.Type == "setting" {
		settingStr := settingMsg.Data.(string)
		log.Logger.Info("Front setting data", zap.Any("data", settingStr))
		setting := model.LLMSetting{}
		err = json.Unmarshal([]byte(settingStr), &setting)
		if err != nil {
			log.Logger.Error("UnmarshalSettingError", zap.Any("UnmarshalSettingError", err))
			return
		}

		if strings.TrimSpace(setting.PromptUuid) != "" {
			ai := AI_setting_dao.New()
			aiSetting, err := ai.GetAISettingByUUID(context.Background(), setting.PromptUuid)
			if err != nil {
				log.Logger.Error("GetAISettingByUUIDError", zap.Any("GetAISettingByUUIDError", err))
				setting.PromptText = defaultPrompt
			} else {
				setting.PromptText = aiSetting.Personality
			}
		} else if strings.TrimSpace(setting.PromptText) != "" {
			setting.PromptText = setting.PromptText + "我将和你进行实时对话"
		} else {
			setting.PromptText = defaultPrompt
		}

		c.LlmSetting = &setting
		log.Logger.Info("LlmSetting", zap.Any("LlmSetting", c.LlmSetting))
	} else {
		log.Logger.Error("ReadSettingJsonError", zap.Any("ReadSettingJsonError", err))
		c.LlmSetting = &model.LLMSetting{
			PromptText: defaultPrompt,
			PromptUuid: "",
		}
	}

	convDAO := conversation_dao.New()
	var conversation *model.Conversation
	convUUID := strings.TrimSpace(c.LlmSetting.ConversationUuid)
	if convUUID != "" {
		existing, getErr := convDAO.GetConversationByUUID(context.Background(), &model.Conversation{
			UUID:   convUUID,
			UserID: c.UserID,
		})
		if getErr == nil && existing != nil {
			conversation = existing
		}
	}
	if conversation == nil {
		newConv, createErr := convDAO.CreateConversation(context.Background(), &model.Conversation{
			UserID: c.UserID,
		})
		if createErr != nil {
			log.Logger.Error("CreateConversationError", zap.Any("CreateConversationError", createErr))
			return
		}
		conversation = newConv
	}
	c.Conv = conversation
	_ = c.Conn.WriteJSON(model.WsMessage{
		Type: "conversation",
		Data: map[string]string{
			"uuid": conversation.UUID,
		},
	})

	systemPrompt := c.LlmSetting.PromptText
	apiKey := config.GetConfig().Llm.OpenAiKey
	endpoint := config.GetConfig().Llm.OpenAiEndpoint
	c.LlmHandler = llm_service.NewLLMHandler(context.Background(), apiKey, endpoint, systemPrompt)

	const maxReadErrors = 5
	readErrorsCount := 0
	for {
		var msg model.WsMessage
		err := c.Conn.ReadJSON(&msg)
		// 错误消息处理机制，连续5次读取错误，就关闭连接
		if err != nil {
			if isNormalWsClose(err) {
				return
			}
			if readErrorsCount < maxReadErrors {
				log.Logger.Error("ReadJsonError", zap.Any("ReadJsonError", err))
				readErrorsCount++
				continue
			} else {
				c.Close()
				return
			}
		}
		readErrorsCount = 0

		// 调用消息处理方法
		handler, ok := c.MsgHandler[msg.Type]
		if ok {
			err := GetServerInstance().AddTask(Task{
				Handler: handler,
				Args:    []interface{}{msg},
			})
			if err != nil {
				log.Logger.Error("AddTaskError", zap.Any("AddTaskError", err))
				continue
			}
		} else {
			log.Logger.Error("Unknown message type", zap.Any("type", msg.Type))
			continue
		}
	}
}

func (c *Client) PingHandler(args ...interface{}) error {
	log.Logger.Info("Front ping ws_server connection")
	pongMsg := model.WsMessage{
		Type: "pong",
		Data: nil,
	}
	marshal, err := json.Marshal(pongMsg)
	if err != nil {
		log.Logger.Error("Marshal pongMsg", zap.Any("pongMsg", pongMsg))
		return err
	}
	err = c.Conn.WriteMessage(websocket.TextMessage, marshal)
	if err != nil {
		log.Logger.Error("WritePongError", zap.Any("WritePongError", err))
		return err
	}
	return nil
}

func (c *Client) StopHandler(args ...interface{}) error {
	msg, err := convertToWsMessage(args...)
	if err != nil {
		log.Logger.Error("convertToWsMessage", zap.Any("convertToWsMessage", err))
		return err
	}

	log.Logger.Info("Front stoped ws_server connection", zap.Any("data", msg.Data))
	err = c.Close()
	if err != nil {
		log.Logger.Error("CloseConnectionError", zap.Any("CloseConnectionError", err))
		return err
	}
	return nil
}

func (c *Client) WebrtcOfferHandler(args ...interface{}) error {
	log.Logger.Info("触发webrtcofferHandler")

	msg, err := convertToWsMessage(args...)
	if err != nil {
		log.Logger.Error("convertToWsMessage", zap.Any("convertToWsMessage", err))
		return err
	}

	log.Logger.Info("Front webrtc-offer data", zap.Any("data", msg.Data))
	go c.InitRustpbx(msg.Data.(string))

	answer := <-c.AnswerChan
	answerMsg := &model.WsMessage{
		Type: "webrtc-answer",
		Data: answer,
	}
	log.Logger.Info("webrtc-offer answer", zap.Any("answer", answer))
	err = c.Conn.WriteJSON(answerMsg)
	if err != nil {
		log.Logger.Error("WriteJsonError", zap.Any("WriteJsonError", err))
		return err
	}
	// 开启tts返回语音消息
	c.OpenTts = true
	// 开启asr返回语音识别消息
	c.OpenAsr = true
	return nil
}

func (c *Client) NumberHandler(args ...interface{}) error {
	return nil
}

func (c *Client) TextHandler(args ...interface{}) error {
	msg, err := convertToWsMessage(args...)
	if err != nil {
		log.Logger.Error("convertToWsMessage", zap.Any("convertToWsMessage", err))
		return err
	}

	convService := conversation_dao.New()
	text := msg.Data.(string)
	// 为本次对话生成唯一playID
	playId := fmt.Sprintf("llm-%s", uuid.New().String())

	if c.OpenAsr {
		err := c.Conn.WriteJSON(model.WsMessage{
			Type: "llmConv",
			Data: model.LlmConv{
				PlayId:   playId,
				Type:     "text",
				Role:     0,
				Content:  text,
				Sequence: c.MsgCount,
			},
		})
		if err != nil {
			log.Logger.Error("WriteJsonError", zap.Any("WriteJsonError", err))
			return err
		}
	}

	// 记录用户的消息
	c.MsgCount++
	message, err := convService.AddMessage(context.Background(), &model.Message{
		ConversationID:   c.Conv.ID,
		ConversationUUID: c.Conv.UUID,
		Role:             0,
		Content:          text,
		Sequence:         c.MsgCount,
	})
	if err != nil {
		log.Logger.Error("AddMessageError", zap.Any("AddMessageError", err))
		return err
	}
	log.Logger.Info("AddMessage", zap.Any("message", message))

	// 查询知识库
	namespaceUuid := c.LlmSetting.NamespaceUuid
	log.Logger.Info("查询知识库UUID", zap.Any("uuid", namespaceUuid))
	namespaces := make([]string, 0, len(namespaceUuid))
	if len(namespaceUuid) > 0 {
		for _, uuid := range namespaceUuid {
			namespace, err := text_dao.New().GetNameSpaceByUUID(context.Background(), uuid)
			if err != nil {
				log.Logger.Error("GetNameSpaceByUUIDError", zap.Any("GetNameSpaceByUUIDError", err))
				return err
			}
			namespaces = append(namespaces, namespace.Name)
		}
	}

	// 调用llm
	stream, playId, err := c.LlmHandler.QueryStream(config.GetConfig().Llm.OpenAiModel, text, playId, namespaces)
	if err != nil {
		return err
	}
	log.Logger.Info("QueryStream", zap.Any("playId", playId), zap.Any("text", text))

	// 用于存储完整的消息
	var strBuffer string

	for msg := range stream {
		strBuffer += msg
		err := c.Conn.WriteJSON(model.WsMessage{
			Type: "llmConv",
			Data: model.LlmConv{
				PlayId:   playId,
				Type:     "text",
				Role:     1,
				Content:  msg,
				Sequence: c.MsgCount,
			},
		})
		if err != nil {
			log.Logger.Error("WriteJsonError", zap.Any("WriteJsonError", err))
			continue
		}

	}

	// 如果开启了tts，就发送语音消息
	if c.OpenTts && strBuffer != "" {
		err := c.rustpbxClient.TTS(strBuffer, "", playId, false, nil)
		if err != nil {
			log.Logger.Error("TTSError", zap.Any("TTSError", err))
		}
	}

	// 记录ai的消息
	c.MsgCount++
	message, err = convService.AddMessage(context.Background(), &model.Message{
		ConversationID:   c.Conv.ID,
		ConversationUUID: c.Conv.UUID,
		Role:             1,
		Content:          strBuffer,
		Sequence:         c.MsgCount,
	})
	if err != nil {
		log.Logger.Error("AddMessageError", zap.Any("AddMessageError", err))
		return err
	}
	log.Logger.Info("AddMessage", zap.Any("message", message))

	// 发送结束消息
	err = c.Conn.WriteJSON(model.WsMessage{
		Type: "llmRes",
		Data: model.LlmConv{
			PlayId:  playId,
			Type:    "end",
			Content: "",
		},
	})
	if err != nil {
		log.Logger.Error("WriteJsonError", zap.Any("WriteJsonError", err))
		return err
	}

	log.Logger.Info("LLM stream completed", zap.Any("playId", playId), zap.Any("text", text))
	return nil
}

func (c *Client) WebSearchHandler(args ...interface{}) error {
	msg, err := convertToWsMessage(args...)
	if err != nil {
		log.Logger.Error("convertToWsMessage", zap.Any("convertToWsMessage", err))
		return err
	}
	playId := fmt.Sprintf("llm-%s", uuid.New().String())

	log.Logger.Info("WebSearchHandler", zap.Any("msg", msg))

	err = c.Conn.WriteJSON(model.WsMessage{
		Type: "llmConv",
		Data: model.LlmConv{
			PlayId:   playId,
			Type:     "text",
			Role:     0,
			Content:  msg.Data.(string),
			Sequence: c.MsgCount,
		},
	})
	if err != nil {
		log.Logger.Error("WriteJsonError", zap.Any("WriteJsonError", err))
	}

	convService := conversation_dao.New()
	c.MsgCount++
	message, err := convService.AddMessage(context.Background(), &model.Message{
		ConversationID:   c.Conv.ID,
		ConversationUUID: c.Conv.UUID,
		Role:             0,
		Content:          msg.Data.(string),
		Sequence:         c.MsgCount,
	})
	if err != nil {
		log.Logger.Error("AddMessageError", zap.Any("AddMessageError", err))
		return err
	}
	log.Logger.Info("AddMessage", zap.Any("message", message))

	text, err := c.LlmHandler.WebSearch(config.GetConfig().Llm.OpenAiModel, msg.Data.(string))
	if err != nil {
		log.Logger.Error("WebSearchHandler", zap.Any("WebSearchHandler", err))
		return err
	}

	err = c.Conn.WriteJSON(model.WsMessage{
		Type: "llmConv",
		Data: model.LlmConv{
			PlayId:   playId,
			Type:     "text",
			Role:     1,
			Content:  text,
			Sequence: c.MsgCount,
		},
	})
	if err != nil {
		log.Logger.Error("WriteJsonError", zap.Any("WriteJsonError", err))
	}

	// 记录ai的消息
	c.MsgCount++
	message, err = convService.AddMessage(context.Background(), &model.Message{
		ConversationID:   c.Conv.ID,
		ConversationUUID: c.Conv.UUID,
		Role:             1,
		Content:          text,
		Sequence:         c.MsgCount,
	})
	if err != nil {
		log.Logger.Error("AddMessageError", zap.Any("AddMessageError", err))
		return err
	}
	log.Logger.Info("AddMessage", zap.Any("message", message))

	log.Logger.Info("LLM stream completed", zap.Any("playId", playId), zap.Any("text", text))
	return nil
}

func (c *Client) ImgHandler(args ...interface{}) error {
	msg, err := convertToWsMessage(args...)
	if err != nil {
		log.Logger.Error("convertToWsMessage", zap.Any("convertToWsMessage", err))
		return err
	}
	playId := fmt.Sprintf("llm-%s", uuid.New().String())

	log.Logger.Info("ImgHandler", zap.Any("msg", msg))

	err = c.Conn.WriteJSON(model.WsMessage{
		Type: "llmConv",
		Data: model.LlmConv{
			PlayId:   playId,
			Type:     "text",
			Role:     0,
			Content:  msg.Data.(string),
			Sequence: c.MsgCount,
		},
	})
	if err != nil {
		log.Logger.Error("WriteJsonError", zap.Any("WriteJsonError", err))
	}

	convService := conversation_dao.New()
	c.MsgCount++
	message, err := convService.AddMessage(context.Background(), &model.Message{
		ConversationID:   c.Conv.ID,
		ConversationUUID: c.Conv.UUID,
		Role:             0,
		Content:          msg.Data.(string),
		Sequence:         c.MsgCount,
	})
	if err != nil {
		log.Logger.Error("AddMessageError", zap.Any("AddMessageError", err))
		return err
	}
	log.Logger.Info("AddMessage", zap.Any("message", message))

	text, err := llm_service.ImageToText(msg.Data.(string))
	if err != nil {
		log.Logger.Error("ImageToText", zap.Any("ImageToText", err))
		return err
	}

	err = c.Conn.WriteJSON(model.WsMessage{
		Type: "llmConv",
		Data: model.LlmConv{
			PlayId:   playId,
			Type:     "text",
			Role:     1,
			Content:  text,
			Sequence: c.MsgCount,
		},
	})
	if err != nil {
		log.Logger.Error("WriteJsonError", zap.Any("WriteJsonError", err))
	}

	// 记录ai的消息
	c.MsgCount++
	message, err = convService.AddMessage(context.Background(), &model.Message{
		ConversationID:   c.Conv.ID,
		ConversationUUID: c.Conv.UUID,
		Role:             1,
		Content:          text,
		Sequence:         c.MsgCount,
	})
	if err != nil {
		log.Logger.Error("AddMessageError", zap.Any("AddMessageError", err))
		return err
	}
	log.Logger.Info("AddMessage", zap.Any("message", message))

	log.Logger.Info("LLM stream completed", zap.Any("playId", playId), zap.Any("text", text))
	return nil
}

func convertToWsMessage(args ...interface{}) (model.WsMessage, error) {
	if len(args) == 0 {
		return model.WsMessage{}, errors.New("missing argument")
	}
	msg, ok := args[0].(model.WsMessage)
	if !ok {
		return model.WsMessage{}, errors.New("invalid argument type")
	}
	return msg, nil
}
