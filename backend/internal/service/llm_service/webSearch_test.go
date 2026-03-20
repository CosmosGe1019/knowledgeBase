package llm_service_test

import (
	"context"
	"fmt"
	"rustpbx-backend/config"
	"rustpbx-backend/internal/service/llm_service"
	"testing"
)

func TestWebSearch(t *testing.T) {
	apiKey := config.GetConfig().Llm.OpenAiKey
	endPoint := config.GetConfig().Llm.OpenAiEndpoint

	llmHandler := llm_service.NewLLMHandler(context.Background(), apiKey, endPoint, "你负责调用tavily服务，联网搜索用户的问题")

	searchResult, err := llmHandler.WebSearch("hunyuan-turbo-latest", "樊振东加盟德甲")

	if err != nil {
		t.Fatalf("WebSearch failed: %v", err) // 输出错误信息并终止测试
	}

	fmt.Println("Search result:", searchResult)
}

func TestTavilySearch(t *testing.T) {
	searchResult, err := llm_service.TavilySearch("樊振东加盟德甲")
	if err != nil {
		return
	}
	res := searchResult.Results
	fmt.Println(res)
}
