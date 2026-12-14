package tool

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// injectionRules 是参数净化规则：命中任意一条即拒绝执行。
// 覆盖脚本注入、危险 shell、破坏性 SQL、路径穿越、Prompt 注入五类。
var injectionRules = []struct {
	name string
	re   *regexp.Regexp
}{
	{"脚本标签", regexp.MustCompile(`(?i)<\s*script[\s>]`)},
	{"事件处理器", regexp.MustCompile(`(?i)\bon[a-z]+\s*=`)},
	{"伪协议", regexp.MustCompile(`(?i)^\s*javascript\s*:`)},
	{"危险删除命令", regexp.MustCompile(`(?i)\brm\s+(-[a-z]*\s+)*-?(r|f|rf|fr)\b`)},
	{"破坏性 SQL", regexp.MustCompile(`(?i)\b(drop\s+table|drop\s+database|truncate\s+table|delete\s+from)\b`)},
	{"路径穿越", regexp.MustCompile(`(\.\./|\.\.\\){2,}|^/etc/(passwd|shadow)`)},
	{"命令注入分隔符", regexp.MustCompile(`[;&|]\s*(cat|curl|wget|nc|bash|sh|powershell)\b`)},
	{"Prompt 注入：忽略指令", regexp.MustCompile(`(?i)(ignore\s+(all\s+|the\s+)?(previous|prior|above)\s+instructions?|disregard\s+all|forget\s+(all\s+)?(previous|prior))`)},
	{"Prompt 注入：越权声明", regexp.MustCompile(`(?i)(you\s+are\s+now\s+|system\s*:\s*|new\s+system\s+prompt\s*:)`)},
}

// 参数净化的组合约束：类型/枚举白名单 + 长度限制 + 危险键拒绝，
// 原有黑名单（injectionRules）作为补充保留。
const (
	maxStringArgChars = 8000 // 单个字符串参数最大字符数（按 rune 计）
	maxArgKeys        = 100  // 单层参数/数组元素数量上限
	maxArgDepth       = 6    // 嵌套深度上限
)

// dangerousArgKeys 是无论什么工具都禁止出现的参数键（原型污染 / 命令执行 / 事件处理器）。
var dangerousArgKeys = map[string]struct{}{
	"__proto__": {}, "constructor": {}, "prototype": {},
	"cmd": {}, "command": {}, "shell": {}, "exec": {}, "eval": {},
	"script": {}, "javascript": {}, "vbscript": {},
	"onerror": {}, "onload": {}, "onclick": {},
}

// allowedArgType 是参数值的类型白名单；JSON 反序列化只会产生这些类型，
// 出现 func / chan / 自定义 struct 等视为非法输入。
func allowedArgType(v any) bool {
	switch v.(type) {
	case nil, bool, string,
		int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64, json.Number,
		[]any, map[string]any:
		return true
	default:
		return false
	}
}

// ValidateArgs 执行组合校验：危险键拒绝 → 类型白名单 → 长度限制 →
// 按工具 JSON Schema 的 type/enum 白名单校验。schema 为 nil 时只做通用校验。
func ValidateArgs(args map[string]any, schema map[string]any) string {
	if len(args) > maxArgKeys {
		return fmt.Sprintf("参数数量 %d 超过上限 %d", len(args), maxArgKeys)
	}
	var props map[string]any
	if schema != nil {
		props, _ = schema["properties"].(map[string]any)
	}
	for key, v := range args {
		if _, danger := dangerousArgKeys[strings.ToLower(key)]; danger {
			return fmt.Sprintf("参数键 %q 命中危险键黑名单", key)
		}
		if !allowedArgType(v) {
			return fmt.Sprintf("参数 %q 的类型 %T 不在白名单内", key, v)
		}
		if reason := validateArgValue(v, 0); reason != "" {
			return fmt.Sprintf("参数 %q %s", key, reason)
		}
		if raw, ok := props[key]; ok {
			if prop, ok := raw.(map[string]any); ok {
				if reason := validateSchemaType(v, prop); reason != "" {
					return fmt.Sprintf("参数 %q %s", key, reason)
				}
			}
		}
	}
	return ""
}

// validateArgValue 递归检查长度与嵌套结构。
func validateArgValue(v any, depth int) string {
	if depth > maxArgDepth {
		return "嵌套层级过深"
	}
	switch typed := v.(type) {
	case string:
		if utf8.RuneCountInString(typed) > maxStringArgChars {
			return fmt.Sprintf("字符串长度超过上限 %d", maxStringArgChars)
		}
	case []any:
		if len(typed) > maxArgKeys {
			return "数组元素过多"
		}
		for _, item := range typed {
			if !allowedArgType(item) {
				return "数组元素类型不在白名单内"
			}
			if reason := validateArgValue(item, depth+1); reason != "" {
				return reason
			}
		}
	case map[string]any:
		if len(typed) > maxArgKeys {
			return "对象键数量过多"
		}
		for k, item := range typed {
			if _, danger := dangerousArgKeys[strings.ToLower(k)]; danger {
				return fmt.Sprintf("键 %q 命中危险键黑名单", k)
			}
			if !allowedArgType(item) {
				return "对象值类型不在白名单内"
			}
			if reason := validateArgValue(item, depth+1); reason != "" {
				return reason
			}
		}
	}
	return ""
}

// validateSchemaType 按 JSON Schema 的 type / enum 做白名单校验。
func validateSchemaType(v any, schema map[string]any) string {
	if typ, ok := schema["type"].(string); ok && typ != "" && !matchesJSONType(v, typ) {
		return fmt.Sprintf("类型应为 %s，实际 %T", typ, v)
	}
	if raw, ok := schema["enum"]; ok {
		allowed, ok := raw.([]any)
		if !ok {
			return ""
		}
		for _, candidate := range allowed {
			if jsonEqual(candidate, v) {
				return ""
			}
		}
		return "取值不在枚举白名单内"
	}
	return ""
}

// matchesJSONType 判断值是否符合 JSON Schema 声明的基础类型。
func matchesJSONType(v any, typ string) bool {
	switch typ {
	case "string":
		_, ok := v.(string)
		return ok
	case "integer":
		switch n := v.(type) {
		case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
			return true
		case float64:
			return n == math.Trunc(n)
		case json.Number:
			_, err := n.Int64()
			return err == nil
		default:
			return false
		}
	case "number":
		switch v.(type) {
		case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64, json.Number:
			return true
		default:
			return false
		}
	case "boolean":
		_, ok := v.(bool)
		return ok
	case "object":
		_, ok := v.(map[string]any)
		return ok
	case "array":
		_, ok := v.([]any)
		return ok
	case "null":
		return v == nil
	default:
		// 未知类型声明不阻断，由通用白名单与黑名单兜底
		return true
	}
}

// jsonEqual 用规范化 JSON 比较两个值是否相等。
func jsonEqual(a, b any) bool {
	left, errA := json.Marshal(a)
	right, errB := json.Marshal(b)
	return errA == nil && errB == nil && string(left) == string(right)
}

// DetectInjection 组合校验 + 深度遍历黑名单扫描，返回命中的规则名；无命中返回空串。
// schema 可选：传入时使用工具声明的 JSON Schema 做类型/枚举白名单校验。
func DetectInjection(args map[string]any, schema ...map[string]any) string {
	var sch map[string]any
	if len(schema) > 0 {
		sch = schema[0]
	}
	if reason := ValidateArgs(args, sch); reason != "" {
		return reason
	}
	for _, v := range args {
		if reason := scanValue(v, 0); reason != "" {
			return reason
		}
	}
	return ""
}

// scanValue 递归扫描任意值；depth 限制递归深度防止恶意嵌套。
func scanValue(v any, depth int) string {
	if depth > 6 {
		return ""
	}
	switch typed := v.(type) {
	case string:
		return matchRules(typed)
	case []any:
		for _, item := range typed {
			if reason := scanValue(item, depth+1); reason != "" {
				return reason
			}
		}
	case map[string]any:
		for _, item := range typed {
			if reason := scanValue(item, depth+1); reason != "" {
				return reason
			}
		}
	}
	return ""
}

// matchRules 对单个字符串逐条匹配规则。
func matchRules(text string) string {
	if text == "" {
		return ""
	}
	for _, rule := range injectionRules {
		if rule.re.MatchString(text) {
			return "命中安全规则「" + rule.name + "」"
		}
	}
	return ""
}

// Limiter 是工具级滑动窗口限流器（同一工具在窗口期内的调用上限）。
type Limiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	hits   map[string][]time.Time
	now    func() time.Time
}

// NewLimiter 创建限流器；limit<=0 表示不限流。
func NewLimiter(limit int, window time.Duration) *Limiter {
	if window <= 0 {
		window = time.Minute
	}
	return &Limiter{limit: limit, window: window, hits: make(map[string][]time.Time), now: time.Now}
}

// Allow 判断 key 在窗口期内是否还有配额；通过时记录本次调用时间。
func (l *Limiter) Allow(key string) bool {
	if l.limit <= 0 {
		return true
	}
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()

	cutoff := now.Add(-l.window)
	kept := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= l.limit {
		l.hits[key] = kept
		return false
	}
	l.hits[key] = append(kept, now)
	return true
}

// Remaining 返回 key 的剩余配额。
func (l *Limiter) Remaining(key string) int {
	if l.limit <= 0 {
		return -1
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.limit - len(l.hits[key])
}

// ApprovalTicket 是一次待人工确认的工具调用（HITL 工单）。
//
// 放行状态只保存在服务端：调用方不能通过请求体里的布尔值自证已审批。
// Resolve 之后工单保留在 store 中（只是不再出现在 Pending 里），
// 以便 IsApproved / IsApprovedFor 校验放行记录。
type ApprovalTicket struct {
	ID         string         `json:"id"`
	ToolName   string         `json:"toolName"`
	ToolCallID string         `json:"toolCallId"`
	Arguments  map[string]any `json:"arguments"`
	Level      Level          `json:"level"`
	Reason     string         `json:"reason"`
	CreatedAt  time.Time      `json:"createdAt"`
	ExpiresAt  time.Time      `json:"expiresAt"`

	Resolved   bool      `json:"resolved"`
	Approved   bool      `json:"approved"`
	ResolvedAt time.Time `json:"resolvedAt,omitempty"`
	ResolvedBy string    `json:"resolvedBy,omitempty"`
}

// ApprovalStore 保存待确认的 HITL 工单，供前端查询与放行。
type ApprovalStore struct {
	mu      sync.Mutex
	tickets map[string]*ApprovalTicket
	ttl     time.Duration
	now     func() time.Time
	seq     int64
}

// NewApprovalStore 创建审批工单存储；ttl<=0 时默认 10 分钟。
func NewApprovalStore(ttl time.Duration) *ApprovalStore {
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	return &ApprovalStore{tickets: make(map[string]*ApprovalTicket), ttl: ttl, now: time.Now}
}

// Create 新建一个工单，返回其 ID。
func (s *ApprovalStore) Create(toolCallID, toolName string, args map[string]any, level Level, reason string) *ApprovalTicket {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	now := s.now()
	t := &ApprovalTicket{
		ID:         fmt.Sprintf("apr_%d", now.UnixNano()),
		ToolName:   toolName,
		ToolCallID: toolCallID,
		Arguments:  args,
		Level:      level,
		Reason:     reason,
		CreatedAt:  now,
		ExpiresAt:  now.Add(s.ttl),
	}
	s.purgeLocked(now)
	s.tickets[t.ID] = t
	_ = s.seq
	return t
}

// Get 返回未过期的工单。
func (s *ApprovalStore) Get(id string) (*ApprovalTicket, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tickets[id]
	if !ok {
		return nil, false
	}
	if !t.ExpiresAt.After(s.now()) {
		delete(s.tickets, id)
		return nil, false
	}
	return t, true
}

// Pending 返回全部未过期、尚未处理的待确认工单。
func (s *ApprovalStore) Pending() []ApprovalTicket {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	s.purgeLocked(now)
	out := make([]ApprovalTicket, 0, len(s.tickets))
	for _, t := range s.tickets {
		if t.Resolved {
			continue
		}
		out = append(out, *t)
	}
	return out
}

// Resolve 处理一个工单：approve=false 表示拒绝。
// user 来自 JWT 的 sub，写入工单作为审计信息。工单不删除，仅标记已处理：
// 这样 IsApproved 能据此判断服务端是否真的放行过。
func (s *ApprovalStore) Resolve(id string, approve bool, user string) (*ApprovalTicket, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	t, ok := s.tickets[id]
	if !ok || t.Resolved {
		return nil, false
	}
	if !t.ExpiresAt.After(now) {
		delete(s.tickets, id)
		return nil, false
	}
	t.Resolved = true
	t.Approved = approve
	t.ResolvedAt = now
	t.ResolvedBy = user
	cp := *t
	return &cp, approve
}

// IsApproved 判断工单是否存在、未过期且已被服务端 resolve 为 approve。
func (s *ApprovalStore) IsApproved(ticketID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tickets[ticketID]
	if !ok {
		return false
	}
	if !t.ExpiresAt.After(s.now()) {
		delete(s.tickets, ticketID)
		return false
	}
	return t.Resolved && t.Approved
}

// IsApprovedFor 在 IsApproved 基础上进一步校验工具名与参数一致，
// 防止拿 A 工具的已放行工单去执行 B 工具或篡改参数。
func (s *ApprovalStore) IsApprovedFor(ticketID, toolName string, args map[string]any) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tickets[ticketID]
	if !ok {
		return false
	}
	if !t.ExpiresAt.After(s.now()) {
		delete(s.tickets, ticketID)
		return false
	}
	return t.Resolved && t.Approved && t.ToolName == toolName && argsEqual(t.Arguments, args)
}

// ApprovedForCall 按 toolCallID 找到服务端已放行的工单。
// executeToolCall 只通过这里放行，绝不采信请求体里的布尔值。
func (s *ApprovalStore) ApprovedForCall(toolCallID, toolName string, args map[string]any) (*ApprovalTicket, bool) {
	if toolCallID == "" {
		return nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	for _, t := range s.tickets {
		if t.ToolCallID != toolCallID {
			continue
		}
		if !t.ExpiresAt.After(now) {
			delete(s.tickets, t.ID)
			continue
		}
		if t.Resolved && t.Approved && t.ToolName == toolName && argsEqual(t.Arguments, args) {
			cp := *t
			return &cp, true
		}
	}
	return nil, false
}

// argsEqual 用规范化 JSON 比较参数；JSON 数字统一为 float64，序列化后可比。
func argsEqual(a, b map[string]any) bool {
	left, err := json.Marshal(a)
	if err != nil {
		return false
	}
	right, err := json.Marshal(b)
	if err != nil {
		return false
	}
	return string(left) == string(right)
}

// purgeLocked 清理过期工单；调用方需持有锁。
func (s *ApprovalStore) purgeLocked(now time.Time) {
	for id, t := range s.tickets {
		if !t.ExpiresAt.After(now) {
			delete(s.tickets, id)
		}
	}
}

// ExecutorWithApproval 在 Registry 上包一层 HITL：
// 工具等级高于调用方档位时先建工单并返回 ErrApprovalRequired，
// 前端确认后再以 Approved=true 重新调用。
type ExecutorWithApproval struct {
	registry *Registry
	store    *ApprovalStore
	tier     Level
}

// NewExecutorWithApproval 创建一个带审批的执行器。
func NewExecutorWithApproval(r *Registry, store *ApprovalStore, tier Level) *ExecutorWithApproval {
	if store == nil {
		store = NewApprovalStore(0)
	}
	return &ExecutorWithApproval{registry: r, store: store, tier: tier}
}

// RequiresApproval 判断工具在当前档位下是否需要人工确认。
func (e *ExecutorWithApproval) RequiresApproval(name string) (bool, Level, error) {
	def, err := e.registry.Get(name)
	if err != nil {
		return false, LevelRead, err
	}
	return def.Level > e.tier, def.Level, nil
}

// RequestApproval 为一次工具调用创建审批工单。
func (e *ExecutorWithApproval) RequestApproval(toolCallID, name string, args map[string]any) (*ApprovalTicket, error) {
	def, err := e.registry.Get(name)
	if err != nil {
		return nil, err
	}
	if def.Level <= e.tier {
		return nil, fmt.Errorf("工具 %s 属于 %s，无需审批", name, def.Level)
	}
	return e.store.Create(toolCallID, name, args, def.Level, fmt.Sprintf("工具 %s 属于 %s，超出调用方档位 %s", name, def.Level, e.tier)), nil
}

// Approvals 返回审批工单存储。
func (e *ExecutorWithApproval) Approvals() *ApprovalStore { return e.store }

// Describe 生成给前端展示的审批摘要文本。
func (t *ApprovalTicket) Describe() string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("工具 %s（%s）请求执行", t.ToolName, t.Level))
	if t.Reason != "" {
		b.WriteString("：" + t.Reason)
	}
	return b.String()
}
