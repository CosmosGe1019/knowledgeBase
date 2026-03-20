package llm_service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"rustpbx-backend/config"
	"rustpbx-backend/internal/dao/text_dao"
	"rustpbx-backend/internal/model"
	"rustpbx-backend/internal/service/knowledge_service"
	"rustpbx-backend/internal/utils/file_util"
	"rustpbx-backend/pkg/log"
	"strings"
	"time"

	"github.com/sashabaranov/go-openai"
	"github.com/sirupsen/logrus"
	"go.uber.org/zap"
)

// WeatherParams定义获取天气函数的参数结构
type WeatherParams struct {
	City string `json:"city"` //城市名称
	Date string `json:"date"` //日期
}

// SearchParams 定义搜索关键词
type SearchParams struct {
	Query string `json:"query"` // Search query
}

// Weather7DResult 定义7天天气查询结果结构
type Weather7DResult struct {
	Code  string `json:"code"`
	Daily []struct {
		FxDate       string `json:"fxDate"`
		TempMax      string `json:"tempMax"`
		TempMin      string `json:"tempMin"`
		TextDay      string `json:"textDay"`
		TextNight    string `json:"textNight"`
		WindDirDay   string `json:"windDirDay"`
		WindScaleDay string `json:"windScaleDay"`
	} `json:"daily"`
}

// SearchResult 定义搜索结果
type SearchResult struct {
	Results []struct {
		Title   string `json:"title"`
		URL     string `json:"url"`
		Content string `json:"content"`
	} `json:"results"`
}

// 定义天气函数调用
var defineFunction = []openai.FunctionDefinition{
	{
		Name:        "get_city_weather",
		Description: "用户需要查询某个城市某天的天气信息",
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"city": {
					"type": "string",
					"description": "城市名称，例如：北京"
				},
				"date":{
					"type": "string",
					"description": "日期,例如:2025年7月30日"
				}
			},
			"required": ["city","date"]
		}`),
	},
	{
		Name:        "web_search",
		Description: "使用Tavily搜索引擎在互联网上搜索信息，当需要最新信息或本地知识库中没有的信息时使用",
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"query": {
					"type": "string",
					"description": "搜索查询内容"
				}
			},
			"required": ["query"]
		}`),
	},
}

// NewLLMHandler 创建新的LLM处理器
func NewLLMHandler(ctx context.Context, apiKey, endpoint, systemPrompt string) *LLMHandler {
	config := openai.DefaultConfig(apiKey)
	config.BaseURL = endpoint
	client := openai.NewClientWithConfig(config)
	// 创建系统消息
	messages := []openai.ChatCompletionMessage{
		{
			Role:    openai.ChatMessageRoleSystem,
			Content: systemPrompt,
		},
	}

	llmHandler := &LLMHandler{
		Client:      client,
		SystemMsg:   systemPrompt,
		Ctx:         ctx,
		Messages:    messages,
		HangupChan:  make(chan struct{}),
		InterruptCh: make(chan struct{}, 1),
	}
	return llmHandler
}

type LLMHandler model.LLMHandler

// QueryStream 流式处理LLM响应，将生成的文本分段发送到通道
func (h *LLMHandler) QueryStream(model, text string, playID string, namespaces []string) (<-chan string, string, error) {
	h.Mutex.Lock()
	defer h.Mutex.Unlock()

	if h.Logger == nil {
		h.Logger = logrus.StandardLogger()
	}

	var knowledgeData string

	// 查询知识库
	if len(namespaces) != 0 {
		log.Logger.Info("查询知识库", zap.Any("namespaces", namespaces))
		knowledges := make([]string, 0, len(namespaces)*2)
		for _, namespace := range namespaces {
			knowledge, err := knowledge_service.Get().BasicSearch(namespace, text)
			if err != nil {
				h.Logger.WithError(err).Error("Failed to search knowledge")
				knowledge = nil
			}
			// Pinecone 没有结果时，回退到本地数据库 chunks（避免配置/网络问题导致知识库不可用）
			if len(knowledge) == 0 {
				td := text_dao.New()
				ns, nsErr := td.GetNameSpaceByName(context.Background(), namespace)
				if nsErr == nil {
					localChunks, lcErr := td.GetChunkTextsByNamespaceID(context.Background(), ns.ID, int(config.GetConfig().Pinecone.TopK)*6)
					if lcErr == nil && len(localChunks) > 0 {
						knowledge = append(knowledge, localChunks...)
					} else {
						paths, pErr := td.GetRecentFilePathsByNamespaceID(context.Background(), ns.ID, 2)
						if pErr == nil && len(paths) > 0 {
							for _, p := range paths {
								raw, rErr := file_util.FileToString(p)
								if rErr != nil || raw == "" {
									continue
								}
								if len(raw) > 4000 {
									raw = raw[:4000]
								}
								knowledge = append(knowledge, raw)
							}
						}
					}
				}
			}
			knowledges = append(knowledges, knowledge...)
		}

		log.Logger.Info("知识库内容", zap.Any("knowledges", knowledges))

		knowledgeData = fmt.Sprintf("请根据知识库内容回答用户问题，以下为知识库,{{{%s}}},以上为知识库", strings.Join(knowledges, "\n"))
	} else {
		log.Logger.Info("未传入知识库参数")
	}

	// 添加当前日期上下文
	currentDate := time.Now().Format(time.RFC3339)
	textWithDate := fmt.Sprintf("%s\n当前日期：%s\n用户问题：%s", knowledgeData, currentDate, text)

	// 添加用户消息到历史记录
	h.Messages = append(h.Messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleUser,
		Content: textWithDate,
	})

	// 构造OpenAI请求
	if model == "" {
		model = openai.GPT4o
	}
	request := openai.ChatCompletionRequest{
		Model:       model,
		Messages:    h.Messages,
		Temperature: 0.7,
		Tools: []openai.Tool{
			{
				Type:     openai.ToolTypeFunction,
				Function: &defineFunction[0], // Weather function
			},
		},

		Stream: true,
	}

	h.Logger.WithField("playID", playID).Info("Starting LLM stream with playID")

	// 创建用于发送响应分段的通道
	segmentsChan := make(chan string)

	// 缓冲区收集文本直到遇到标点
	var buffer string
	fullResponse := ""
	var weatherParams *WeatherParams

	type completeToolCall struct {
		ID       string
		Function openai.FunctionCall
	}
	toolCallMap := make(map[string]*completeToolCall) // key: call ID
	// 正则表达式检测标点符号（支持中英文）
	punctuationRegex := regexp.MustCompile(`([.,;:!?，。！？；：])\s*`)

	// 创建流式响应
	stream, err := h.Client.CreateChatCompletionStream(h.Ctx, request)
	if err != nil {
		close(segmentsChan)
		return nil, "", fmt.Errorf("error creating chat completion stream: %w", err)
	}

	// 使用defer确保流和通道正确关闭
	go func() {
		defer stream.Close()
		defer close(segmentsChan)

		// 处理流式响应
		for {
			response, err := stream.Recv()
			if err != nil {
				if err.Error() == "EOF" {
					// 流正常关闭
					break
				}
				h.Logger.WithError(err).Error("Error receiving from stream")
				break
			}

			if len(response.Choices) == 0 {
				continue
			}

			delta := response.Choices[0].Delta

			// 处理工具调用分片
			for _, toolCallDelta := range delta.ToolCalls {
				callID := toolCallDelta.ID
				// 初始化该call ID的工具调用（如果不存在）
				if _, exists := toolCallMap[callID]; !exists {
					toolCallMap[callID] = &completeToolCall{
						ID: callID,
						Function: openai.FunctionCall{
							Name:      toolCallDelta.Function.Name,
							Arguments: "", // 后续累积参数
						},
					}
				}
				// 累积参数分片（关键：拼接同一个call ID的Arguments）
				toolCall := toolCallMap[callID]
				toolCall.Function.Arguments += toolCallDelta.Function.Arguments
			}
			// 处理内容（如果没有工具调用）
			if delta.Content != "" && len(toolCallMap) == 0 {
				content := delta.Content
				buffer += content
				fullResponse += content

				// 在缓冲区中查找标点符号
				matches := punctuationRegex.FindAllStringSubmatchIndex(buffer, -1)
				if len(matches) > 0 {
					lastIdx := 0
					for _, match := range matches {
						// 提取从上次位置到标点符号的片段
						segment := buffer[lastIdx:match[1]]
						if segment != "" {
							// 将片段发送到通道
							segmentsChan <- segment
						}
						lastIdx = match[1]
					}

					// 保留缓冲区中的剩余文本
					if lastIdx < len(buffer) {
						buffer = buffer[lastIdx:]
					} else {
						buffer = ""
					}
				}
			}
		}

		// 发送缓冲区中剩余的文本
		if buffer != "" {
			segmentsChan <- buffer
		}

		// 没有工具调用时，本次流就是最终回答：写入历史并结束（避免重复再请求一次导致答案重复）
		if len(toolCallMap) == 0 {
			if fullResponse != "" {
				h.Messages = append(h.Messages, openai.ChatCompletionMessage{
					Role:    openai.ChatMessageRoleAssistant,
					Content: fullResponse,
				})
			}
			return
		}

		// 处理工具调用
		if len(toolCallMap) > 0 {
			for _, toolCall := range toolCallMap {
				h.Logger.Info(zap.String("callID", toolCall.ID), zap.String("arguments", toolCall.Function.Arguments))

				functionName := toolCall.Function.Name
				switch functionName {
				case "get_city_weather":
					weatherParams = &WeatherParams{}
					if err := json.Unmarshal([]byte(toolCall.Function.Arguments), weatherParams); err != nil {
						h.Logger.Error("解析城市失败", zap.Any("UnmarshalErr", err))
						continue
					}
					h.Logger.Info("查询天气的城市", zap.Any("city", weatherParams.City))
					h.Logger.Info("查询天气的日期", zap.Any("date", weatherParams.Date))

					// 获取7天天气信息
					weather, err := GetWeatherFromAPI(weatherParams.City)
					if err != nil {
						h.Logger.Error("获取城市天气失败", zap.Any("getWeatherErr", err))
						continue
					}

					var tmsg = []openai.ChatCompletionMessage{
						{
							Role:    openai.ChatMessageRoleUser,
							Content: "查询城市: " + weatherParams.City,
						},
					}

					for _, day := range weather.Daily {
						tmsg = append(tmsg, []openai.ChatCompletionMessage{
							{
								Role:    openai.ChatMessageRoleUser,
								Content: day.FxDate + " 最低温度: " + day.TempMin + "°C" + " 最高温度: " + day.TempMax + "°C" + " 白天天气: " + day.TextDay + " 夜间天气: " + day.TextNight,
							},
						}...)
					}
					h.Messages = append(h.Messages, tmsg...)
				}
			}
		}

		// After processing all tool calls, create a new request to get the final response
		request := openai.ChatCompletionRequest{
			Model:    model,
			Messages: h.Messages,
			Stream:   true,
		}

		// Create new stream
		stream2, err := h.Client.CreateChatCompletionStream(h.Ctx, request)
		if err != nil {
			h.Logger.Error("创建二次对话流失败", zap.Any("createStreamErr", err))
			return
		}
		defer stream2.Close()

		// Reset buffers
		buffer = ""
		fullResponse = ""

		// Process the second response
		for {
			response, err := stream2.Recv()
			if err != nil {
				if err.Error() == "EOF" {
					break
				}
				h.Logger.Error("接收二次对话流失败", zap.Any("recvStreamErr", err))
				break
			}

			if len(response.Choices) == 0 {
				continue
			}

			if response.Choices[0].Delta.Content != "" {
				content := response.Choices[0].Delta.Content
				buffer += content
				fullResponse += content

				// Check for punctuation in buffer
				matches := punctuationRegex.FindAllStringSubmatchIndex(buffer, -1)
				if len(matches) > 0 {
					lastIdx := 0
					for _, match := range matches {
						segment := buffer[lastIdx:match[1]]
						if segment != "" {
							segmentsChan <- segment
						}
						lastIdx = match[1]
					}

					if lastIdx < len(buffer) {
						buffer = buffer[lastIdx:]
					} else {
						buffer = ""
					}
				}
			}
		}

		// Send remaining text in buffer
		if buffer != "" {
			segmentsChan <- buffer
		}

		// Add final assistant response to conversation history
		if fullResponse != "" {
			h.Messages = append(h.Messages, openai.ChatCompletionMessage{
				Role:    openai.ChatMessageRoleAssistant,
				Content: fullResponse,
			})
		}

	}()
	return segmentsChan, playID, nil
}

// Query 查询LLM并获取响应（非流式版本，用于兼容性）
func (h *LLMHandler) Query(model, text string) (string, error) {
	h.Mutex.Lock()
	defer h.Mutex.Unlock()

	// 添加当前日期上下文
	currentDate := time.Now().Format(time.RFC3339)
	textWithDate := fmt.Sprintf("当前日期：%s\n用户问题：%s", currentDate, text)
	// 添加用户消息到历史记录
	h.Messages = append(h.Messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleUser,
		Content: textWithDate,
	})

	// 构造OpenAI请求
	if model == "" {
		model = openai.GPT4o
	}
	request := openai.ChatCompletionRequest{
		Model:       model,
		Messages:    h.Messages,
		Temperature: 0.7,
		Tools: []openai.Tool{
			{
				Type:     openai.ToolTypeFunction,
				Function: &defineFunction[0], // Weather function
			},
		},
	}

	// 发送请求到OpenAI
	response, err := h.Client.CreateChatCompletion(h.Ctx, request)
	if err != nil {
		return "", fmt.Errorf("error querying OpenAI: %v", err)
	}

	// 处理响应
	message := response.Choices[0].Message
	h.Messages = append(h.Messages, message)

	var weatherParams *WeatherParams
	var content string
	content = message.Content

	if len(message.ToolCalls) > 0 {
		for _, toolCall := range message.ToolCalls {
			functionName := toolCall.Function.Name
			switch functionName {
			case "get_city_weather":
				weatherParams = &WeatherParams{}
				if err := json.Unmarshal([]byte(toolCall.Function.Arguments), weatherParams); err != nil {
					log.Logger.Error("解析城市失败", zap.Any("UnmarshalErr", err))
					continue
				}
				log.Logger.Info("查询天气的城市", zap.Any("city", weatherParams.City))

				weather, err := GetWeatherFromAPI(weatherParams.City)
				if err != nil {
					log.Logger.Error("获取城市天气失败", zap.Any("getWeatherErr", err))
					continue
				}

				var tmsg []openai.ChatCompletionMessage
				tmsg = append(tmsg, openai.ChatCompletionMessage{
					Role:    openai.ChatMessageRoleUser,
					Content: "查询城市: " + weatherParams.City,
				})

				for _, day := range weather.Daily {
					tmsg = append(tmsg, []openai.ChatCompletionMessage{
						{
							Role:    openai.ChatMessageRoleUser,
							Content: day.FxDate + " 最高温度: " + day.TempMax + "°C" + " 最低温度: " + day.TempMin + "°C" + " 白天天气: " + day.TextDay + " 夜间天气: " + day.TextNight,
						},
					}...)
				}
				h.Messages = append(h.Messages, tmsg...)

			}
		}

		resp2, err := h.Client.CreateChatCompletion(h.Ctx, openai.ChatCompletionRequest{
			Model:    model,
			Messages: h.Messages,
		})
		if err != nil {
			log.Logger.Error("queryErr", zap.Any("queryErr", err))
			return "", err
		}
		content = resp2.Choices[0].Message.Content
	}

	return content, nil
}

func (h *LLMHandler) WebSearch(model, text string) (string, error) {
	h.Mutex.Lock()
	defer h.Mutex.Unlock()

	// 添加当前日期上下文
	currentDate := time.Now().Format(time.RFC3339)
	textWithDate := fmt.Sprintf("当前日期：%s\n用户问题：%s", currentDate, text)

	h.Messages = append(h.Messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleUser,
		Content: textWithDate,
	})

	request := openai.ChatCompletionRequest{
		Model:    model,
		Messages: h.Messages,
		Tools: []openai.Tool{
			{
				Type:     openai.ToolTypeFunction,
				Function: &defineFunction[1],
			},
		},
	}

	resp, err := h.Client.CreateChatCompletion(h.Ctx, request)
	if err != nil {
		return "", fmt.Errorf("error querying OpenAI: %v", err)
	}

	message := resp.Choices[0].Message
	// 记录助手消息（包含可能存在的 ToolCalls）
	h.Messages = append(h.Messages, message)

	searchParams := &SearchParams{}

	toolcalls := message.ToolCalls
	if len(toolcalls) > 0 {
		for _, toolcall := range toolcalls {
			if toolcall.Function.Name == "web_search" {
				if err := json.Unmarshal([]byte(toolcall.Function.Arguments), searchParams); err != nil {
					log.Logger.Error("解析搜索参数失败", zap.Any("UnmarshalErr", err))
					continue
				}
				fmt.Println("searchParams " + searchParams.Query)
				searchResults, err := TavilySearch(searchParams.Query)
				if err != nil {
					log.Logger.Error("执行搜索失败", zap.Any("searchErr", err))
					continue
				}

				// 将搜索结果作为 Tool 消息添加，而不是 User 消息
				h.Messages = append(h.Messages, openai.ChatCompletionMessage{
					Role:       openai.ChatMessageRoleTool,
					Content:    formatSearchResults(searchResults),
					ToolCallID: toolcall.ID,
				})
			}
		}

		// 处理完所有工具调用后，再次请求 LLM
		request2 := openai.ChatCompletionRequest{
			Model:    model,
			Messages: h.Messages,
		}

		resp2, err := h.Client.CreateChatCompletion(h.Ctx, request2)
		if err != nil {
			return "", fmt.Errorf("error querying OpenAI second time: %v", err)
		}

		// 记录最终助手的消息
		finalMessage := resp2.Choices[0].Message
		h.Messages = append(h.Messages, finalMessage)
		return finalMessage.Content, nil
	}

	// 如果没有工具调用，直接返回消息内容
	return message.Content, nil
}

// 格式化搜索结果辅助函数
func formatSearchResults(searchResults *SearchResult) string {
	var sb strings.Builder
	sb.WriteString("这是联网搜索到的参考信息：\n")
	for i, result := range searchResults.Results {
		sb.WriteString(fmt.Sprintf("[%d] 标题: %s\nURL: %s\n内容: %s\n\n", i+1, result.Title, result.URL, result.Content))
	}
	sb.WriteString("请结合以上搜索结果详细回答用户问题，如果搜索结果中包含相关链接，请在回答中引用。")
	return sb.String()
}

// Reset 清除对话历史但保留系统提示
func (h *LLMHandler) Reset() {
	h.Mutex.Lock()
	defer h.Mutex.Unlock()

	// 重置为仅包含系统消息
	h.Messages = []openai.ChatCompletionMessage{
		{
			Role:    openai.ChatMessageRoleSystem,
			Content: h.SystemMsg,
		},
	}
}

// getWeatherFromAPI 调用和风天气API获取天气数据
func GetWeatherFromAPI(city string) (*Weather7DResult, error) {
	locationID, err := GetLocationID(city)
	if err != nil {
		return nil, err
	}

	apiKey := config.GetConfig().Weather.WeatherApiKey
	domain := "nu5ctufcqd.re.qweatherapi.com/"
	path := "/v7/weather/7d"

	params := url.Values{}
	params.Add("location", locationID)
	params.Add("key", apiKey)

	url := "https://" + domain + path + "?" + params.Encode()

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API请求失败: %s", resp.Status)
	}

	var result Weather7DResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	log.Logger.Info("weather_result", zap.Any("weather_result", result))
	if result.Code != "200" {
		return nil, fmt.Errorf("API返回错误: %s", result.Code)
	}

	return &result, nil
}

// getLocationID 根据城市名称获取location ID
func GetLocationID(city string) (string, error) {
	apiKey := config.GetConfig().Weather.WeatherApiKey
	domain := "nu5ctufcqd.re.qweatherapi.com/"
	path := "geo/v2/city/lookup"
	params := url.Values{}
	params.Add("location", city)
	params.Add("key", apiKey)

	url := "https://" + domain + path + "?" + params.Encode()

	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API请求失败: %s", resp.Status)
	}

	var result struct {
		Code     string `json:"code"`
		Location []struct {
			ID string `json:"id"`
		} `json:"location"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if result.Code != "200" || len(result.Location) == 0 {
		return "", fmt.Errorf("未找到城市: %s", city)
	}

	return result.Location[0].ID, nil
}

// TavilySearch performs a search using the Tavily API
func TavilySearch(query string) (*SearchResult, error) {
	apiKey := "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"
	url := "https://api.tavily.com/search"

	requestBody := map[string]interface{}{
		"query": query,
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("error marshaling request body: %v", err)
	}
	req, err := http.NewRequest("POST", url, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error making request to Tavily API: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("error Tavily API returned non-200 status: %v", resp.StatusCode)
	}

	var result SearchResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("error decoding Tavily API response: %v", err)
	}
	return &result, nil
}
