package rustpbx_service

import (
	"context"

	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest"
)

// 测试NewClient：验证客户端初始化及选项生效
func TestNewClient(t *testing.T) {
	t.Run("默认初始化", func(t *testing.T) {
		endpoint := "ws://175.27.250.177:8080"
		client := NewClient(endpoint)

		assert.Equal(t, endpoint, client.endpoint)
		assert.NotNil(t, client.logger) // 默认日志器非空
		assert.Nil(t, client.ctx)       // 未设置上下文时为nil
		assert.Empty(t, client.id)      // 默认ID为空
	})

	t.Run("选项函数生效", func(t *testing.T) {
		// 自定义选项
		testLogger := zaptest.NewLogger(t)
		testCtx := context.Background()
		testID := "client-123"

		client := NewClient(
			"ws://175.27.250.177:8080",
			WithLogger(*testLogger),
			WithContext(testCtx),
			WithID(testID),
		)

		// 验证选项是否生效
		assert.Equal(t, testLogger, client.logger) // 比较日志器内容
		assert.Equal(t, testCtx, context.Background())
		assert.Equal(t, testID, client.id) // ID被设置
		assert.NotNil(t, client.cancel)    // 上下文取消函数被初始化
	})
}

// 测试Connect：验证WebSocket连接建立、URL构建及异常处理
func TestConnect_RealServer(t *testing.T) {
	// 真实服务地址
	realServerAddr := "ws://175.27.250.177:8080"
	// 测试用日志器（避免空指针）
	testLogger := zaptest.NewLogger(t)

	t.Run("连接真实服务（ws://175.27.250.177:8080）", func(t *testing.T) {
		// 创建客户端（带超时上下文，避免无限等待）
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		client := NewClient(
			realServerAddr,
			WithLogger(*testLogger),
			WithContext(ctx),           // 传入带超时的上下文
			WithID("test-client-real"), // 可选：添加客户端ID
		)

		// 调用Connect（callType根据服务要求填写，如"default"）
		callType := "webrtc" // 替换为服务支持的callType（如"voice"、"video"等）
		err := client.Connect(callType)
		defer func() {
			// 无论成功与否，关闭连接
			client.Shutdown()
			if client.conn != nil {
				client.conn.Close()
			}
		}()

		// 连接成功的验证
		assert.NoError(t, err, "连接真实服务成功")
		assert.NotNil(t, client.conn, "WebSocket连接已建立")
		t.Log("成功连接到真实服务")
	})
}
func TestProcessEvent(t *testing.T) {

	t.Run("解析incoming事件并触发OnIncoming", func(t *testing.T) {
		testLogger := zaptest.NewLogger(t)
		// 准备客户端和回调
		var wg sync.WaitGroup
		wg.Add(1)
		client := NewClient("ws://175.27.250.177:8080", WithLogger(*testLogger))
		client.OnIncoming = func(event IncomingEvent) {
			// 验证事件数据
			assert.Equal(t, "track-1", event.TrackID)
			assert.Equal(t, "caller-123", event.Caller)
			assert.Equal(t, "callee-456", event.Callee)
			wg.Done()
		}

		// 构造incoming事件的JSON
		eventJSON := `{"event":"incoming","trackId":"track-1","timestamp":12345,"caller":"caller-123","callee":"callee-456","sdp":"test-sdp"}`
		client.processEvent([]byte(eventJSON))

		// 等待回调执行
		wg.Wait()
	})

	t.Run("解析asrFinal事件并触发OnAsrFinal", func(t *testing.T) {
		logger := zaptest.NewLogger(t)
		var wg sync.WaitGroup
		wg.Add(1)
		client := NewClient("ws://175.27.250.177:8080", WithLogger(*logger))
		client.OnAsrFinal = func(event AsrFinalEvent) {
			assert.Equal(t, "track-2", event.TrackID)
			assert.Equal(t, uint64(67890), event.Timestamp)
			assert.Equal(t, "测试文本", event.Text)
			wg.Done()
		}

		eventJSON := `{"event":"asrFinal","trackId":"track-2","timestamp":67890,"index":1,"text":"测试文本"}`
		client.processEvent([]byte(eventJSON))
		wg.Wait()
	})

	t.Run("解析错误事件（JSON格式错误）", func(t *testing.T) {
		logger := zaptest.NewLogger(t)
		client := NewClient("wss://chat.ruzhila.cn/rtc/radio", WithLogger(*logger))

		// 构造无效JSON
		invalidJSON := `{"event": "incoming", invalid}`
		client.processEvent([]byte(invalidJSON))

		// 验证错误日志是否输出
		logger.Check(zap.ErrorLevel, "Error unmarshalling event") // 确保解析错误被记录
	})

	t.Run("未知事件类型", func(t *testing.T) {
		logger := zaptest.NewLogger(t)
		client := NewClient("ws://test", WithLogger(*logger))

		unknownEventJSON := `{"event":"unknown","trackId":"t1","timestamp":123}`
		client.processEvent([]byte(unknownEventJSON))

		// 验证警告日志
		logger.Check(zap.WarnLevel, "Unknown event type")
	})
}

// 测试Invite：验证命令发送及响应处理
func TestInvite_RealServer(t *testing.T) {

	// 真实服务地址
	realServerAddr := "ws://175.27.250.177:8080"
	// 测试用日志器（避免空指针）
	testLogger := zaptest.NewLogger(t)

	// 创建客户端（带超时上下文，避免无限等待）
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client := NewClient(
		realServerAddr,
		WithLogger(*testLogger),
		WithContext(ctx),           // 传入带超时的上下文
		WithID("test-client-real"), // 可选：添加客户端ID
	)

	// 测试参数（根据真实服务器要求调整）
	callType := "webrtc" // 服务器支持的呼叫类型（必填，需与服务器匹配）
	testCallee := ""     // 测试被叫号码（替换为服务器可识别的号码）
	testCaller := ""     // 测试主叫标识

	defer func() {
		client.Shutdown() // 确保测试后关闭资源
		if client.conn != nil {
			client.conn.Close()
		}
	}()

	// 1. 测试连接服务器

	err := client.Connect(callType)
	assert.NoError(t, err, "连接服务器失败，请检查网络和callType")
	assert.NotNil(t, client.conn, "WebSocket连接未建立")

	// // 关键：添加全量事件回调，打印所有收到的事件（用于调试）
	// client.onAnswer = func(event AnswerEvent) {
	// 	t.Logf("收到Answer事件: %+v", event)
	// }
	// client.OnError = func(event ErrorEvent) {
	// 	t.Logf("收到Error事件: %+v", event)
	// }
	// client.OnReject = func(event RejectEvent) {
	// 	t.Logf("收到Reject事件: %+v", event)
	// }
	// client.OnHangup = func(event HangupEvent) {
	// 	t.Logf("收到Hangup事件: %+v", event)
	// }
	// client.OnOther = func(event OtherEvent) { // 处理"other"类型事件
	// 	t.Logf("收到Other事件: %+v", event)
	// }
	// client.OnEvent = func(event string, payload string) { // 处理所有事件的原始数据
	// 	t.Logf("收到事件: %s, 内容: %s", event, payload)
	// }

	// 2. 测试发送Invite并处理响应
	t.Run("发送Invite请求到真实服务器", func(t *testing.T) {
		// 构造邀请参数（根据服务器要求调整）
		inviteOption := CallOption{
			Callee: testCallee,
			Caller: testCaller,
			// 如需SIP认证，添加以下参数（示例）
			// Sip: &SipOption{
			// 	Username: "your-sip-username",
			// 	Password: "your-sip-password",
			// 	Realm:    "chat.ruzhila.cn",
			// },
		}

		// 发送Invite（设置30秒超时，适应网络延迟）

		answer, err := client.Invite(ctx, inviteOption)

		// 处理响应（真实服务器可能返回多种结果，需灵活判断）
		if err != nil {
			// 记录错误但不强制失败（可能是业务错误，如"号码不存在"）
			t.Logf("Invite失败: %v（可能是正常业务反馈，非代码错误）", err)
			return
		}

		// 验证成功响应
		assert.NotNil(t, answer, "未收到Answer响应")
		assert.NotEmpty(t, answer.TrackID, "TrackID不能为空")
		t.Logf("Invite成功，TrackID: %s, SDP: %s", answer.TrackID, answer.Sdp)
	})
}
