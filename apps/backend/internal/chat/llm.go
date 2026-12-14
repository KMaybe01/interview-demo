package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	openai "github.com/sashabaranov/go-openai"
	"interview-demo/backend/internal/model"
)

type LLMService struct {
	client *openai.Client
}

func NewLLMService(apiKey string) *LLMService {
	config := openai.DefaultConfig(apiKey)
	client := openai.NewClientWithConfig(config)

	return &LLMService{
		client: client,
	}
}

// NewAgnesLLMService 创建一个指向 Agnes AI OpenAI 兼容端点的 LLMService。
// Base URL: https://apihub.agnes-ai.com/v1
func NewAgnesLLMService(apiKey string) *LLMService {
	config := openai.DefaultConfig(apiKey)
	config.BaseURL = "https://apihub.agnes-ai.com/v1"
	client := openai.NewClientWithConfig(config)

	return &LLMService{
		client: client,
	}
}

// NewGeminiLLMService 创建一个指向 Gemini OpenAI 兼容端点的 LLMService。
// Gemini 的 OpenAI 兼容端点: https://generativelanguage.googleapis.com/v1beta/openai/
// 认证方式与 OpenAI 相同 (Authorization: Bearer <apiKey>)。
func NewGeminiLLMService(apiKey string) *LLMService {
	config := openai.DefaultConfig(apiKey)
	config.BaseURL = "https://generativelanguage.googleapis.com/v1beta/openai/"
	client := openai.NewClientWithConfig(config)

	return &LLMService{
		client: client,
	}
}

func toOpenAIMessages(messages []model.Message) []openai.ChatCompletionMessage {
	openaiMessages := make([]openai.ChatCompletionMessage, len(messages))
	for i, msg := range messages {
		role := openai.ChatMessageRoleUser
		switch msg.Role {
		case "assistant":
			role = openai.ChatMessageRoleAssistant
		case "system":
			role = openai.ChatMessageRoleSystem
		case "tool":
			role = openai.ChatMessageRoleTool
		}
		openaiMessages[i] = openai.ChatCompletionMessage{
			Role:    role,
			Content: msg.Content,
		}
	}
	return openaiMessages
}

func (s *LLMService) Chat(ctx context.Context, messages []model.Message, modelName string) (*model.ChatResponse, error) {
	if modelName == "" {
		modelName = openai.GPT3Dot5Turbo
	}

	openaiMessages := toOpenAIMessages(messages)

	resp, err := s.client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model:    modelName,
			Messages: openaiMessages,
		},
	)

	if err != nil {
		return nil, fmt.Errorf("API 调用失败: %w", err)
	}
	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("API 响应为空（choices 长度为 0）")
	}

	return &model.ChatResponse{
		Message: model.Message{
			Role:    "assistant",
			Content: resp.Choices[0].Message.Content,
		},
		Usage: model.Usage{
			PromptTokens:     resp.Usage.PromptTokens,
			CompletionTokens: resp.Usage.CompletionTokens,
			TotalTokens:      resp.Usage.TotalTokens,
		},
	}, nil
}

func (s *LLMService) ChatStream(ctx context.Context, messages []model.Message, modelName string) (*openai.ChatCompletionStream, error) {
	if modelName == "" {
		modelName = openai.GPT3Dot5Turbo
	}

	openaiMessages := toOpenAIMessages(messages)

	stream, err := s.client.CreateChatCompletionStream(
		ctx,
		openai.ChatCompletionRequest{
			Model:    modelName,
			Messages: openaiMessages,
			Stream:   true,
		},
	)

	if err != nil {
		return nil, fmt.Errorf("流式 API 调用失败: %w", err)
	}

	return stream, nil
}

// sendChunk 向 ch 发送一个分块；ctx 取消（客户端断开）时立即放弃发送，
// 避免在没有接收方时永久阻塞在 channel 写入上。
func sendChunk(ctx context.Context, ch chan<- model.StreamChunk, chunk model.StreamChunk) {
	select {
	case ch <- chunk:
	case <-ctx.Done():
	}
}

// ReadStream 保留原有签名以兼容外部调用方，内部使用 background ctx。
// 需要响应客户端断连的场景请使用 ReadStreamWithContext。
func ReadStream(stream *openai.ChatCompletionStream, ch chan<- model.StreamChunk) {
	ReadStreamWithContext(context.Background(), stream, ch)
}

// ReadStreamWithContext 把流式响应写入 ch；ctx 取消时退出，
// 防止客户端断开后仍向无人接收的 channel 写入造成 goroutine 泄漏。
func ReadStreamWithContext(ctx context.Context, stream *openai.ChatCompletionStream, ch chan<- model.StreamChunk) {
	defer close(ch)

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		response, err := stream.Recv()
		if err == io.EOF {
			sendChunk(ctx, ch, model.StreamChunk{Done: true})
			return
		}

		if err != nil {
			sendChunk(ctx, ch, model.StreamChunk{
				Content: fmt.Sprintf("错误: %v", err),
				Done:    true,
			})
			return
		}

		if len(response.Choices) > 0 {
			sendChunk(ctx, ch, model.StreamChunk{
				Content: response.Choices[0].Delta.Content,
				Done:    false,
			})
		}
	}
}

// MockChatStreamReason 在真实 API 不可用时生成降级的模拟流式响应（仅用于演示）。
func MockChatStreamReason(ctx context.Context, input string, reason string, ch chan<- model.StreamChunk) {
	defer close(ch)

	mockResponses := []string{
		"API 调用失败: " + reason,
		"\n\n这是一个降级的模拟响应。由于真实 API 不可用，",
		"系统使用本地模拟模式生成回复。",
		"\n\n请稍后重试。",
	}
	doMock(ctx, ch, mockResponses)
}

func doMock(ctx context.Context, ch chan<- model.StreamChunk, responses []string) {
	for _, text := range responses {
		for _, r := range []rune(text) {
			select {
			case <-ctx.Done():
				return
			case ch <- model.StreamChunk{Content: string(r), Done: false}:
			}
			time.Sleep(30 * time.Millisecond)
		}
	}

	sendChunk(ctx, ch, model.StreamChunk{Done: true})
}

type ResponseWithTools struct {
	Message   model.Message
	Usage     model.Usage
	ToolCalls []model.ToolCall
}

func (s *LLMService) ChatWithTools(ctx context.Context, messages []model.Message, modelName string, tools []model.ToolDefinition) (*ResponseWithTools, error) {
	if modelName == "" {
		modelName = openai.GPT3Dot5Turbo
	}

	openaiMessages := toOpenAIMessages(messages)

	openaiTools := make([]openai.Tool, len(tools))
	for i, tool := range tools {
		openaiTools[i] = openai.Tool{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        tool.Function.Name,
				Description: tool.Function.Description,
				Parameters:  tool.Function.Parameters,
			},
		}
	}

	resp, err := s.client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model:    modelName,
			Messages: openaiMessages,
			Tools:    openaiTools,
		},
	)

	if err != nil {
		return nil, fmt.Errorf("API 调用失败: %w", err)
	}
	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("API 响应为空（choices 长度为 0，无法提取工具调用）")
	}

	var toolCalls []model.ToolCall
	if resp.Choices[0].Message.ToolCalls != nil {
		for _, tc := range resp.Choices[0].Message.ToolCalls {
			var args map[string]interface{}
			if err := json.Unmarshal([]byte(tc.Function.Arguments), &args); err != nil {
				args = make(map[string]interface{})
			}
			toolCalls = append(toolCalls, model.ToolCall{
				ID:        tc.ID,
				Name:      tc.Function.Name,
				Arguments: args,
			})
		}
	}

	return &ResponseWithTools{
		Message: model.Message{
			Role:    "assistant",
			Content: resp.Choices[0].Message.Content,
		},
		Usage: model.Usage{
			PromptTokens:     resp.Usage.PromptTokens,
			CompletionTokens: resp.Usage.CompletionTokens,
			TotalTokens:      resp.Usage.TotalTokens,
		},
		ToolCalls: toolCalls,
	}, nil
}

func (s *LLMService) ChatStreamWithTools(ctx context.Context, messages []model.Message, modelName string, tools []model.ToolDefinition) (*openai.ChatCompletionStream, error) {
	if modelName == "" {
		modelName = openai.GPT3Dot5Turbo
	}

	openaiMessages := toOpenAIMessages(messages)
	openaiTools := make([]openai.Tool, len(tools))
	for i, tool := range tools {
		openaiTools[i] = openai.Tool{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        tool.Function.Name,
				Description: tool.Function.Description,
				Parameters:  tool.Function.Parameters,
			},
		}
	}

	stream, err := s.client.CreateChatCompletionStream(
		ctx,
		openai.ChatCompletionRequest{
			Model:    modelName,
			Messages: openaiMessages,
			Tools:    openaiTools,
			Stream:   true,
		},
	)

	if err != nil {
		return nil, fmt.Errorf("流式 API 调用失败: %w", err)
	}

	return stream, nil
}
