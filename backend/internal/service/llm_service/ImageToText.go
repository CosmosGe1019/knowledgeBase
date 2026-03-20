package llm_service

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"rustpbx-backend/config"
	"rustpbx-backend/pkg/log"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"go.uber.org/zap"
)

// ImageToText 传入图片的url或者图片base64格式  生成图片描述
func ImageToText(url string) (string, error) {

	endpoint := config.GetConfig().Llm.OpenAiEndpoint
	apiKey := config.GetConfig().Llm.OpenAiKey
	client := openai.NewClient(
		option.WithAPIKey(apiKey),    // 混元 APIKey
		option.WithBaseURL(endpoint), // 混元 endpoint
	)

	chatCompletion, err := client.Chat.Completions.New(context.Background(), openai.ChatCompletionNewParams{
		Model: "hunyuan-vision",
		Messages: []openai.ChatCompletionMessageParamUnion{
			{
				OfUser: &openai.ChatCompletionUserMessageParam{
					Role: "user",
					Content: openai.ChatCompletionUserMessageParamContentUnion{
						OfArrayOfContentParts: []openai.ChatCompletionContentPartUnionParam{
							{
								OfText: &openai.ChatCompletionContentPartTextParam{
									Type: "text",
									Text: "描述一下图片内容?",
								},
							},
							{
								OfImageURL: &openai.ChatCompletionContentPartImageParam{
									Type: "image_url",
									ImageURL: openai.ChatCompletionContentPartImageImageURLParam{
										URL: url,
									},
								},
							},
						},
					},
				},
			},
		},
	})

	if err != nil {
		log.Logger.Error("ImageToTextErr", zap.Any("ImageToTextErr", err))
	}

	return chatCompletion.Choices[0].Message.Content, err
}

// 将图片转成base64格式
func ToBase64(filePath string) string {
	imageData, err := os.ReadFile(filePath)
	if err != nil {
		log.Logger.Error("filePathErr", zap.Any("filePathErr", err))
	}
	encodedImage := base64.StdEncoding.EncodeToString(imageData)
	return fmt.Sprintf("data:image/jpeg;base64,%s", encodedImage)
}
