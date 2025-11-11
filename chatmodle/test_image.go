package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/model/ollama"
	"github.com/cloudwego/eino/schema"
)

// 下载图片并转换为 Base64 编码
func imageURLToBase64(filePath string) (string, error) {
	// 1. 读取本地图片文件
	imageBytes, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to read local image: %v", err)
	}
	// 2. 编码为 Base64 字符串
	return base64.StdEncoding.EncodeToString(imageBytes), nil
}

func main() {
	ctx := context.Background()
	modelName := os.Getenv("MODEL_NAME")

	// 关键：确保 BaseURL 用 127.0.0.1（避免 IPv6 问题）
	chatModel, err := ollama.NewChatModel(ctx, &ollama.ChatModelConfig{
		BaseURL: "http://127.0.0.1:11434", // 之前解决过的 IPv6 问题，保持这个配置
		Model:   modelName,
	})
	if err != nil {
		log.Printf("NewChatModel failed, err=%v\n", err)
		return
	}

	// 图片 URL（你原来的图片地址）
	imageURL := "C:\\1.png"

	// 4. 转换图片 URL 为 Base64
	imageBase64, err := imageURLToBase64(imageURL)
	if err != nil {
		log.Fatalf("failed to convert image to base64: %v", err)
	}

	// 5. 构造多模态消息（用 Base64 替换 URL）
	multiModalMsg := &schema.Message{
		Role: schema.User,
		UserInputMultiContent: []schema.MessageInputPart{
			{
				Type: schema.ChatMessagePartTypeText,
				Text: "this picture is a landscape photo, what's the picture's content",
			},
			{
				Type: schema.ChatMessagePartTypeImageURL,
				Image: &schema.MessageInputImage{
					MessagePartCommon: schema.MessagePartCommon{
						// 关键修改：Ollama 要求这里传 Base64 字符串，而非 URL
						URL: of(imageBase64),
					},
					Detail: schema.ImageURLDetailAuto,
				},
			},
		},
	}

	// 调用模型生成响应
	resp, err := chatModel.Generate(ctx, []*schema.Message{multiModalMsg})
	if err != nil {
		log.Fatalf("Generate failed, err=%v", err)
	}

	fmt.Printf("output: \n%v", resp)
}

// 辅助函数：将值转为指针
func of[T any](a T) *T {
	return &a
}
