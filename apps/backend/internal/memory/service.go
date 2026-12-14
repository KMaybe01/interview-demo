package memory

import (
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"interview-demo/backend/internal/model"
)

// 每会话保留的最近消息数与存活时间；进程内演示使用，超出即淘汰。
var (
	maxMemoriesPerConversation = 200
	memoryTTL                  = 24 * time.Hour
)

type Service struct {
	memories map[string][]model.Memory
	mu       sync.RWMutex
}

func NewService() *Service {
	return &Service{
		memories: make(map[string][]model.Memory),
	}
}

// pruneExpiredLocked 清理单会话中已超过 TTL 的记忆，调用方必须持有写锁。
func (s *Service) pruneExpiredLocked(conversationID string, now time.Time) {
	if memoryTTL <= 0 {
		return
	}
	items := s.memories[conversationID]
	if len(items) == 0 {
		return
	}
	kept := items[:0]
	for _, item := range items {
		if now.Sub(item.CreatedAt) <= memoryTTL {
			kept = append(kept, item)
		}
	}
	if len(kept) == 0 {
		delete(s.memories, conversationID)
		return
	}
	s.memories[conversationID] = kept
}

func (s *Service) pruneExpired(conversationID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneExpiredLocked(conversationID, time.Now())
}

func (s *Service) Add(conversationID string, msg model.Message) model.Memory {
	s.mu.Lock()
	defer s.mu.Unlock()

	memory := model.Memory{
		ID:             uuid.New().String(),
		ConversationID: conversationID,
		Content:        msg.Content,
		Role:           msg.Role,
		Importance:     s.calculateImportance(msg),
		CreatedAt:      time.Now(),
		AccessedAt:     time.Now(),
		AccessCount:    0,
	}

	s.pruneExpiredLocked(conversationID, time.Now())
	s.memories[conversationID] = append(s.memories[conversationID], memory)
	if maxMemoriesPerConversation > 0 && len(s.memories[conversationID]) > maxMemoriesPerConversation {
		items := s.memories[conversationID]
		s.memories[conversationID] = items[len(items)-maxMemoriesPerConversation:]
	}
	return memory
}

func (s *Service) Search(conversationID string, query string, topK int) []model.Memory {
	if topK <= 0 {
		return []model.Memory{}
	}
	s.pruneExpired(conversationID)
	now := time.Now()

	// 读锁下只复制候选快照，打分与排序在锁外完成。
	s.mu.RLock()
	memories, exists := s.memories[conversationID]
	if !exists || len(memories) == 0 {
		s.mu.RUnlock()
		return []model.Memory{}
	}
	candidates := make([]model.Memory, 0, len(memories))
	for _, m := range memories {
		if memoryTTL > 0 && now.Sub(m.CreatedAt) > memoryTTL {
			continue
		}
		candidates = append(candidates, m)
	}
	s.mu.RUnlock()

	type scoredMemory struct {
		memory model.Memory
		score  float64
	}

	scored := make([]scoredMemory, 0, len(candidates))
	for _, m := range candidates {
		score := s.calculateRelevanceScore(m.Content, query)
		if score > 0 {
			scored = append(scored, scoredMemory{memory: m, score: score})
		}
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})

	if topK > len(scored) {
		topK = len(scored)
	}

	// 命中记录原地更新访问信息并写回底层 slice，不再只改返回值副本。
	result := make([]model.Memory, 0, topK)
	s.mu.Lock()
	defer s.mu.Unlock()
	stored := s.memories[conversationID]
	for _, item := range scored[:topK] {
		for i := range stored {
			if stored[i].ID != item.memory.ID {
				continue
			}
			stored[i].AccessedAt = now
			stored[i].AccessCount++
			result = append(result, stored[i])
			break
		}
	}
	return result
}

func (s *Service) History(conversationID string, limit int) []model.Memory {
	if limit <= 0 {
		return []model.Memory{}
	}
	s.pruneExpired(conversationID)

	s.mu.RLock()
	defer s.mu.RUnlock()

	memories, exists := s.memories[conversationID]
	if !exists {
		return []model.Memory{}
	}

	if limit > len(memories) {
		limit = len(memories)
	}

	result := make([]model.Memory, limit)
	latest := memories[len(memories)-limit:]
	for i, m := range latest {
		result[len(latest)-1-i] = m
	}
	return result
}

func (s *Service) Summarize(conversationID string) string {
	s.pruneExpired(conversationID)

	s.mu.RLock()
	defer s.mu.RUnlock()

	memories, exists := s.memories[conversationID]
	if !exists || len(memories) == 0 {
		return "暂无对话历史"
	}

	summary := "对话历史摘要："
	for _, m := range memories {
		if m.Role == "user" {
			summary += "\n- 用户: " + truncateString(m.Content, 50)
		}
	}

	return summary
}

func (s *Service) Clear(conversationID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.memories, conversationID)
}

func (s *Service) calculateImportance(msg model.Message) float64 {
	importance := 0.5

	keywords := []string{"重要", "关键", "记住", "提醒", "注意", "必须", "一定"}
	for _, keyword := range keywords {
		if containsString(msg.Content, keyword) {
			importance += 0.1
		}
	}

	if containsString(msg.Content, "?") || containsString(msg.Content, "？") {
		importance += 0.1
	}

	if importance > 1 {
		importance = 1
	}

	return importance
}

func (s *Service) calculateRelevanceScore(content, query string) float64 {
	if query == "" {
		return 0
	}

	queryWords := splitString(query)
	matched := 0

	for _, qw := range queryWords {
		if strings.Contains(content, qw) {
			matched++
		}
	}

	score := float64(matched) / float64(len(queryWords))

	return score
}

func containsString(s, substr string) bool {
	return strings.Contains(s, substr)
}

func splitString(s string) []string {
	var words []string
	current := ""

	for _, c := range s {
		if c == ' ' || c == '，' || c == '。' || c == '？' || c == '！' || c == ',' || c == '.' || c == '?' || c == '!' {
			if current != "" {
				words = append(words, current)
				current = ""
			}
		} else {
			current += string(c)
		}
	}

	if current != "" {
		words = append(words, current)
	}

	return words
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
