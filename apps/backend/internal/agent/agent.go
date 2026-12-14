package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"interview-demo/backend/internal/chat"
	"interview-demo/backend/internal/model"
)

type Service struct {
	llmService *chat.LLMService
	tools      map[string]model.Tool
	mu         sync.RWMutex
}

func NewService(llmService *chat.LLMService) *Service {
	service := &Service{
		llmService: llmService,
		tools:      make(map[string]model.Tool),
	}

	service.registerDefaultTools()

	return service
}

// registerDefaultTools 注册演示用桩工具（demo only）：搜索/提醒等均为本地模拟，
// 不连接真实外部服务；生产实现应替换为受控的工具中心注册。
func (s *Service) registerDefaultTools() {
	s.RegisterTool(model.Tool{
		Name:        "get_current_time",
		Description: "获取当前时间",
		Type:        "function",
		Parameters: map[string]interface{}{
			"type":       "object",
			"properties": map[string]interface{}{},
			"required":   []string{},
		},
	})

	s.RegisterTool(model.Tool{
		Name:        "calculate",
		Description: "执行数学计算",
		Type:        "function",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"expression": map[string]interface{}{
					"type":        "string",
					"description": "数学表达式，如 2+3*4",
				},
			},
			"required": []string{"expression"},
		},
	})

	s.RegisterTool(model.Tool{
		Name:        "search_knowledge",
		Description: "搜索知识库获取相关信息",
		Type:        "function",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"query": map[string]interface{}{
					"type":        "string",
					"description": "搜索查询",
				},
			},
			"required": []string{"query"},
		},
	})

	s.RegisterTool(model.Tool{
		Name:        "web_search",
		Description: "搜索互联网获取信息",
		Type:        "function",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"query": map[string]interface{}{
					"type":        "string",
					"description": "搜索关键词",
				},
			},
			"required": []string{"query"},
		},
	})

	s.RegisterTool(model.Tool{
		Name:        "create_reminder",
		Description: "创建提醒事项",
		Type:        "function",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"title": map[string]interface{}{
					"type":        "string",
					"description": "提醒标题",
				},
				"minutes_later": map[string]interface{}{
					"type":        "number",
					"description": "多少分钟后提醒",
				},
			},
			"required": []string{"title"},
		},
	})
}

func (s *Service) RegisterTool(tool model.Tool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.tools[tool.Name] = tool
}

func (s *Service) Tools() []model.ToolDefinition {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var toolDefs []model.ToolDefinition
	for _, tool := range s.tools {
		toolDefs = append(toolDefs, model.ToolDefinition{
			Type: "function",
			Function: model.FunctionDef{
				Name:        tool.Name,
				Description: tool.Description,
				Parameters:  tool.Parameters,
			},
		})
	}

	return toolDefs
}

func (s *Service) ChatWithTools(ctx context.Context, messages []model.Message, modelName string) (*model.ChatResponse, error) {
	systemPrompt := `你是一个智能助手，可以使用各种工具来帮助用户。
当需要使用工具时，请使用 function calling 来调用相应的工具。
工具调用结果会自动返回给你，请基于结果继续回答用户的问题。
请用中文回答用户的问题。`

	openaiMessages := make([]model.Message, 0, len(messages)+1)
	openaiMessages = append(openaiMessages, model.Message{
		Role:    "system",
		Content: systemPrompt,
	})
	openaiMessages = append(openaiMessages, messages...)

	tools := s.Tools()

	resp, err := s.llmService.ChatWithTools(ctx, openaiMessages, modelName, tools)
	if err != nil {
		return nil, err
	}

	if len(resp.ToolCalls) > 0 {
		toolResults := s.executeToolCalls(ctx, resp.ToolCalls)

		assistantMsg := model.Message{
			Role:    "assistant",
			Content: resp.Message.Content,
		}
		openaiMessages = append(openaiMessages, assistantMsg)

		for _, result := range toolResults {
			toolMsg := model.Message{
				Role:    "tool",
				Content: fmt.Sprintf("工具 %s 的结果: %s", result.Name, result.Result),
			}
			openaiMessages = append(openaiMessages, toolMsg)
		}

		finalResp, err := s.llmService.Chat(ctx, openaiMessages, modelName)
		if err != nil {
			return nil, err
		}

		return finalResp, nil
	}

	return &model.ChatResponse{
		Message: resp.Message,
		Usage:   resp.Usage,
	}, nil
}

func (s *Service) ChatWithToolsStream(ctx context.Context, messages []model.Message, modelName string, onChunk func(string), onDone func()) error {
	systemPrompt := `你是一个智能助手，可以使用各种工具来帮助用户。
当需要使用工具时，请使用 function calling 来调用相应的工具。
工具调用结果会自动返回给你，请基于结果继续回答用户的问题。
请用中文回答用户的问题。`

	openaiMessages := make([]model.Message, 0, len(messages)+1)
	openaiMessages = append(openaiMessages, model.Message{
		Role:    "system",
		Content: systemPrompt,
	})
	openaiMessages = append(openaiMessages, messages...)

	tools := s.Tools()

	stream, err := s.llmService.ChatStreamWithTools(ctx, openaiMessages, modelName, tools)
	if err != nil {
		return err
	}
	defer stream.Close()

	var fullContent string
	var toolCalls []model.ToolCall

	for {
		response, err := stream.Recv()
		if err != nil {
			break
		}

		if len(response.Choices) > 0 {
			delta := response.Choices[0].Delta

			if delta.Content != "" {
				fullContent += delta.Content
				onChunk(delta.Content)
			}

			if delta.ToolCalls != nil {
				for _, tc := range delta.ToolCalls {
					toolCalls = append(toolCalls, model.ToolCall{
						ID:        tc.ID,
						Name:      tc.Function.Name,
						Arguments: parseArguments(tc.Function.Arguments),
					})
				}
			}
		}
	}

	if len(toolCalls) > 0 {
		onChunk("\n\n🔧 正在执行工具调用...\n\n")

		toolResults := s.executeToolCalls(ctx, toolCalls)

		openaiMessages = append(openaiMessages, model.Message{
			Role:    "assistant",
			Content: fullContent,
		})

		for _, result := range toolResults {
			onChunk(fmt.Sprintf("✅ 工具 %s 执行完成\n", result.Name))
			openaiMessages = append(openaiMessages, model.Message{
				Role:    "tool",
				Content: fmt.Sprintf("工具 %s 的结果: %s", result.Name, result.Result),
			})
		}

		finalResp, err := s.llmService.Chat(ctx, openaiMessages, modelName)
		if err != nil {
			return err
		}

		onChunk(finalResp.Message.Content)
	}

	onDone()
	return nil
}

func (s *Service) executeToolCalls(ctx context.Context, toolCalls []model.ToolCall) []model.ToolCall {
	var results []model.ToolCall

	for _, tc := range toolCalls {
		result := model.ToolCall{
			ID:   tc.ID,
			Name: tc.Name,
		}

		// demo only：以下分支返回模拟结果，不代表真实知识库/互联网/提醒服务。
		switch tc.Name {
		case "get_current_time":
			result.Result = time.Now().Format("2006-01-02 15:04:05")

		case "calculate":
			expression, _ := tc.Arguments["expression"].(string)
			if val, err := evaluateExpression(expression); err == nil {
				result.Result = strconv.FormatFloat(val, 'f', -1, 64)
			} else {
				result.Error = err.Error()
			}

		case "search_knowledge":
			query, _ := tc.Arguments["query"].(string)
			result.Result = fmt.Sprintf("搜索 '%s' 的结果：找到相关信息", query)

		case "web_search":
			query, _ := tc.Arguments["query"].(string)
			result.Result = fmt.Sprintf("网络搜索 '%s' 的结果：这是模拟的搜索结果", query)

		case "create_reminder":
			title, _ := tc.Arguments["title"].(string)
			minutesLater := 5.0
			if m, ok := tc.Arguments["minutes_later"].(float64); ok {
				minutesLater = m
			}
			reminderTime := time.Now().Add(time.Duration(minutesLater) * time.Minute)
			result.Result = fmt.Sprintf("提醒已创建：'%s' 将在 %s 提醒您",
				title, reminderTime.Format("15:04"))

		default:
			result.Error = fmt.Sprintf("未知工具: %s", tc.Name)
		}

		results = append(results, result)
	}

	return results
}

func evaluateExpression(expr string) (float64, error) {
	expr = strings.ReplaceAll(expr, "×", "*")
	expr = strings.ReplaceAll(expr, "÷", "/")

	tokens := tokenize(expr)
	if len(tokens) == 0 {
		return 0, fmt.Errorf("无效的表达式")
	}

	if len(tokens) == 3 {
		a, err := strconv.ParseFloat(tokens[0], 64)
		if err != nil {
			return 0, err
		}

		b, err := strconv.ParseFloat(tokens[2], 64)
		if err != nil {
			return 0, err
		}

		switch tokens[1] {
		case "+":
			return a + b, nil
		case "-":
			return a - b, nil
		case "*":
			return a * b, nil
		case "/":
			if b == 0 {
				return 0, fmt.Errorf("除数不能为零")
			}
			return a / b, nil
		case "^":
			return math.Pow(a, b), nil
		}
	}

	return 0, fmt.Errorf("不支持的表达式")
}

func tokenize(expr string) []string {
	var tokens []string
	current := ""

	for _, c := range expr {
		if c == '+' || c == '-' || c == '*' || c == '/' || c == '^' {
			if current != "" {
				tokens = append(tokens, current)
			}
			tokens = append(tokens, string(c))
			current = ""
		} else if c >= '0' && c <= '9' || c == '.' {
			current += string(c)
		}
	}

	if current != "" {
		tokens = append(tokens, current)
	}

	return tokens
}

func parseArguments(argsJSON string) map[string]interface{} {
	var args map[string]interface{}
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return make(map[string]interface{})
	}
	return args
}

func (s *Service) ToolDefinitions() []model.Tool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var tools []model.Tool
	for _, tool := range s.tools {
		tools = append(tools, tool)
	}
	return tools
}
