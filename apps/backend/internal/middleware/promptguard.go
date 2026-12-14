package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"interview-demo/backend/internal/guard"
)

// maxPromptGuardBodyBytes 是扫描前允许读取的最大请求体（1 MiB）。
// 先限制大小再扫描，避免超大 body 造成内存与 CPU 消耗。
const maxPromptGuardBodyBytes = 1 << 20

// PromptGuard 用 internal/guard.InspectInput 作为唯一注入规则源扫描 POST 请求体。
// 保留原有中间件外形：非 POST 直接放行，命中注入返回 403 + matches。
func PromptGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method != http.MethodPost {
			c.Next()
			return
		}

		bodyBytes, err := io.ReadAll(io.LimitReader(c.Request.Body, maxPromptGuardBodyBytes+1))
		if err != nil {
			c.Next()
			return
		}
		if len(bodyBytes) > maxPromptGuardBodyBytes {
			c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, gin.H{
				"error":  "请求体过大",
				"reason": "body_too_large",
			})
			return
		}
		// 回放 body，保证后续 handler 仍能读到完整请求。
		c.Request.Body = io.NopCloser(bytes.NewReader(bodyBytes))

		matches := inspectBody(bodyBytes)
		if len(matches) > 0 {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":   "请求被安全策略拦截",
				"reason":  "detected_prompt_injection",
				"matches": matches,
			})
			return
		}
		c.Next()
	}
}

// inspectBody 扫描请求体中所有字符串值；JSON 解析失败时退回扫描整段原文。
func inspectBody(body []byte) []gin.H {
	var payload any
	if err := json.Unmarshal(body, &payload); err != nil {
		return collectMatches(string(body))
	}
	matches := make([]gin.H, 0)
	seen := make(map[string]struct{})
	walkStrings(payload, func(text string) {
		for _, m := range collectMatches(text) {
			label, _ := m["label"].(string)
			if _, dup := seen[label]; dup {
				continue
			}
			seen[label] = struct{}{}
			matches = append(matches, m)
		}
	})
	return matches
}

// walkStrings 递归访问任意 JSON 值中的字符串。
func walkStrings(v any, visit func(string)) {
	switch typed := v.(type) {
	case string:
		visit(typed)
	case []any:
		for _, item := range typed {
			walkStrings(item, visit)
		}
	case map[string]any:
		for _, item := range typed {
			walkStrings(item, visit)
		}
	}
}

// collectMatches 把 guard 的判定转成中间件的 matches 结构。
func collectMatches(text string) []gin.H {
	res := guard.InspectInput(text)
	if res.Verdict != guard.VerdictBlock {
		return nil
	}
	out := make([]gin.H, 0, len(res.Matches))
	for _, name := range res.Matches {
		out = append(out, gin.H{"pattern": name, "label": "prompt_injection"})
	}
	if len(out) == 0 {
		out = append(out, gin.H{"pattern": res.Reason, "label": "prompt_injection"})
	}
	return out
}
