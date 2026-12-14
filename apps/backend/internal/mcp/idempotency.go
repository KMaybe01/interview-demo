package mcp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sync"
	"time"
)

// startSweeper 启动一个后台 ticker 定期执行 fn，返回幂等的停止函数。
// ServerRegistry 的任务清理与幂等存储复用同一个实现。
func startSweeper(interval time.Duration, fn func()) func() {
	if interval <= 0 {
		interval = time.Minute
	}
	stop := make(chan struct{})
	var once sync.Once
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				fn()
			case <-stop:
				return
			}
		}
	}()
	return func() { once.Do(func() { close(stop) }) }
}

// inputResponsesKey 是 MRTR 输入在 context 中的私有 key。
type inputResponsesKey struct{}

// withInputResponses 把客户端补齐的 MRTR 输入放进 ctx。
func withInputResponses(ctx context.Context, responses []InputResponse) context.Context {
	return context.WithValue(ctx, inputResponsesKey{}, responses)
}

// InputResponsesFrom 从 ctx 取出客户端补齐的 MRTR 输入。
// 返回 false 表示本次是首次调用（provider 应返回 input_required）。
func InputResponsesFrom(ctx context.Context) ([]InputResponse, bool) {
	if ctx == nil {
		return nil, false
	}
	v, ok := ctx.Value(inputResponsesKey{}).([]InputResponse)
	if !ok || len(v) == 0 {
		return nil, false
	}
	return v, true
}

// InputResponseValue 从一组输入响应中取出指定 ID 的字符串值。
func InputResponseValue(responses []InputResponse, id string) (string, bool) {
	for _, r := range responses {
		if r.ID != id {
			continue
		}
		if s, ok := r.Value.(string); ok {
			return s, true
		}
	}
	return "", false
}

// idempotencyEntry 是一次 tools/call 的结果快照。
type idempotencyEntry struct {
	result      json.RawMessage
	requestHash string
	expiresAt   time.Time
}

// idempotencyStore 是内存幂等键存储。
//
// 为什么需要：MRTR 之后响应流中断不能用 Last-Event-ID 重放，
// 客户端只能整包重发，因此副作用工具必须自带幂等键保证「重发 = 回放」。
// 过期条目由后台 ticker 周期性批量清理，写入路径不做全表扫描。
type idempotencyStore struct {
	mu      sync.Mutex
	ttl     time.Duration
	entries map[string]idempotencyEntry
	now     func() time.Time
	stop    func()
}

// newIdempotencyStore 创建幂等存储；ttl<=0 时默认 10 分钟。
func newIdempotencyStore(ttl time.Duration) *idempotencyStore {
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	s := &idempotencyStore{ttl: ttl, entries: make(map[string]idempotencyEntry), now: time.Now}
	s.stop = startSweeper(ttl/2, s.purge)
	return s
}

// Stop 停止后台清理 ticker（幂等）。
func (s *idempotencyStore) Stop() {
	if s.stop != nil {
		s.stop()
	}
}

// load 返回 (结果, 命中, 冲突)。requestHash 与首次写入不一致时视为幂等键冲突。
func (s *idempotencyStore) load(key, requestHash string) (json.RawMessage, bool, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.entries[key]
	if !ok {
		return nil, false, false
	}
	if !entry.expiresAt.After(s.now()) {
		delete(s.entries, key)
		return nil, false, false
	}
	if entry.requestHash != requestHash {
		return nil, false, true
	}
	return entry.result, true, false
}

// store 保存结果快照；序列化失败时静默跳过，不影响主流程。
func (s *idempotencyStore) store(key, requestHash string, result any) {
	raw, err := json.Marshal(result)
	if err != nil {
		return
	}
	s.mu.Lock()
	s.entries[key] = idempotencyEntry{result: raw, requestHash: requestHash, expiresAt: s.now().Add(s.ttl)}
	s.mu.Unlock()
}

// purge 批量清理过期条目；由后台 ticker 调用。
func (s *idempotencyStore) purge() {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	for key, entry := range s.entries {
		if !entry.expiresAt.After(now) {
			delete(s.entries, key)
		}
	}
}

// scopeIdempotencyKey 用用户标识限定幂等键作用域，避免跨用户互相回放。
func scopeIdempotencyKey(user, key string) string { return user + "|" + key }

// hashRequest 对工具名与参数生成稳定哈希，用于检测幂等键复用冲突。
func hashRequest(name string, args map[string]any) string {
	payload, err := json.Marshal(struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	}{name, args})
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}
