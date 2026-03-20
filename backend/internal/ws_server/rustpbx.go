package ws_server

import (
	"go.uber.org/zap"
	"golang.org/x/net/context"
	"rustpbx-backend/config"
	"rustpbx-backend/internal/model"
	"rustpbx-backend/internal/service/rustpbx_service"
	"rustpbx-backend/pkg/log"
	"time"
)

func (c *Client) InitRustpbx(offer string) {

	var recorder *rustpbx_service.RecorderOption

	globalConfig := config.GetConfig()
	// 配置呼叫选项并启动ASR
	callOption := rustpbx_service.CallOption{
		Recorder: recorder,
		Denoise:  true,
		VAD: &rustpbx_service.VADOption{
			Type:      globalConfig.Vad.Model,
			Endpoint:  globalConfig.Vad.Endpoint,
			SecretKey: globalConfig.Vad.SecretKey,
		},
		ASR: &rustpbx_service.ASROption{
			Provider:  globalConfig.Asr.Provider,
			Endpoint:  globalConfig.Asr.Endpoint,
			AppID:     globalConfig.Asr.AppID,
			SecretID:  globalConfig.Asr.SecretID,
			SecretKey: globalConfig.Asr.SecretKey,
			//ModelType: globalConfig.Asr.ModelType,
		},
		TTS: &rustpbx_service.TTSOption{
			Provider:  globalConfig.Tts.Provider,
			Speaker:   globalConfig.Tts.Speaker,
			Endpoint:  globalConfig.Tts.Endpoint,
			AppID:     globalConfig.Tts.AppID,
			SecretID:  globalConfig.Tts.SecretID,
			SecretKey: globalConfig.Tts.SecretKey,
		},
		Offer: offer,
	}

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sigChan := make(chan bool)
	globalConfig = config.GetConfig()
	option := rustpbx_service.CreateClientOption{
		Endpoint:   globalConfig.Rustpbx.Endpoint,
		Logger:     *log.Logger,
		SigChan:    sigChan,
		BreakOnVad: false,
	}

	callType := "webrtc"
	c.rustpbxClient = c.createRustpbx(ctx, option, "")
	// Connect to server
	err := c.rustpbxClient.Connect(callType)
	if err != nil {
		log.Logger.Error("Failed to connect to server", zap.Error(err))
		return
	}
	defer c.rustpbxClient.Shutdown()
	// Start the call
	answer, err := c.rustpbxClient.Invite(ctx, callOption)
	if err != nil {
		log.Logger.Error("Failed to start call", zap.Error(err))
	}

	log.Logger.Info("Received answer", zap.Any("answer", answer))
	c.AnswerChan <- *answer

	// Initial greeting
	err = c.rustpbxClient.TTS("Hello, how can I help you?", "", "", false, nil)
	if err != nil {
		log.Logger.Error("Failed to send initial greeting", zap.Error(err))
	}

	<-sigChan
	log.Logger.Info("Rustpbx disconnected")
}

func (c *Client) createRustpbx(ctx context.Context, option rustpbx_service.CreateClientOption, id string) *rustpbx_service.Client {
	client := rustpbx_service.NewClient(option.Endpoint,
		rustpbx_service.WithLogger(option.Logger),
		rustpbx_service.WithContext(ctx),
		rustpbx_service.WithID(id),
	)

	client.OnClose = func(reason string) {
		option.Logger.Info("OnClose", zap.String("reason", reason))
		option.SigChan <- true
	}
	client.OnEvent = func(event string, payload string) {
		option.Logger.Debug("OnEvent", zap.String("event", event), zap.String("payload", payload))
	}
	client.OnError = func(event rustpbx_service.ErrorEvent) {
		option.Logger.Error("OnError", zap.Any("event", event))
		err := c.Conn.Close()
		if err != nil {
			option.Logger.Error("Failed to close connection", zap.Error(err))
			return
		}
	}
	client.OnDTMF = func(event rustpbx_service.DTMFEvent) {
		option.Logger.Info("OnDTMF", zap.Any("event", event))
	}
	// Handle ASR Final events
	client.OnAsrFinal = func(event rustpbx_service.AsrFinalEvent) {
		if event.Text != "" {
			client.History("user", event.Text)
		}

		client.Interrupt()
		startTime := time.UnixMilli(int64(*event.StartTime))
		endTime := time.UnixMilli(int64(*event.EndTime))
		option.Logger.Info("ASR Final", zap.String("text", event.Text), zap.Any("startTime", startTime), zap.Any("endTime", endTime))
		if event.Text == "" {
			return
		}

		startTime = time.Now()

		msg := model.WsMessage{
			Type: "text",
			Data: event.Text,
		}

		err := GetServerInstance().AddTask(Task{
			Handler: c.MsgHandler["text"],
			Args:    []interface{}{msg},
		})
		if err != nil {
			return
		}

		if err != nil {
			option.Logger.Error("AddTask failed", zap.Error(err))
			return
		}

		option.Logger.Info("LLM streaming completed in", zap.Any("startTime", startTime))
	}
	client.OnHangup = func(event rustpbx_service.HangupEvent) {
		option.Logger.Info("Hangup", zap.Any("reason", event.Reason))
		option.SigChan <- true
	}
	// Handle ASR Delta events (partial results)
	client.OnAsrDelta = func(event rustpbx_service.AsrDeltaEvent) {
		startTime := time.UnixMilli(int64(*event.StartTime))
		endTime := time.UnixMilli(int64(*event.EndTime))
		option.Logger.Debug("ASR Delta", zap.String("text", event.Text), zap.Any("startTime", startTime), zap.Any("endTime", endTime))
		if option.BreakOnVad {
			return
		}
		if err := client.Interrupt(); err != nil {
			option.Logger.Warn("Failed to interrupt TTS", zap.Error(err))
		}

	}
	client.OnSpeaking = func(event rustpbx_service.SpeakingEvent) {
		option.Logger.Info("OnSpeaking")
		if !option.BreakOnVad {
			return
		}
		option.Logger.Info("Interrupting TTS")
		if err := client.Interrupt(); err != nil {
			option.Logger.Warn("Failed to interrupt TTS", zap.Error(err))
		}
	}
	return client
}
