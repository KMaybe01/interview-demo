package middleware

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type cachedResponse struct {
	Data      string
	Status    int
	Headers   map[string]string
	ExpiresAt time.Time
}

type ResponseCache struct {
	mu      sync.RWMutex
	items   map[string]*cachedResponse
	keys    []string
	maxSize int
	ttl     time.Duration
}

var defaultCache = NewResponseCache(200, 30*time.Second)

func NewResponseCache(maxSize int, ttl time.Duration) *ResponseCache {
	return &ResponseCache{
		items:   make(map[string]*cachedResponse),
		keys:    make([]string, 0, maxSize),
		maxSize: maxSize,
		ttl:     ttl,
	}
}

// cacheKey is only meaningful for idempotent GET requests. It never reads the
// request body (which cannot be replayed safely) and includes the query string
// so distinct parameter sets do not share a cache entry.
func cacheKey(c *gin.Context) string {
	raw := fmt.Sprintf("%s:%s:%s", c.Request.Method, c.Request.URL.Path, c.Request.URL.RawQuery)
	hash := md5.Sum([]byte(raw))
	return hex.EncodeToString(hash[:])
}

// isCacheablePath excludes read/write-mixed endpoints that must never be
// served from a response cache (LLM chats, tool calls, MCP/A2A, SSE streams).
func isCacheablePath(path string) bool {
	return !strings.HasPrefix(path, "/api/chat") &&
		!strings.HasPrefix(path, "/api/agents") &&
		!strings.HasPrefix(path, "/api/ai/") &&
		!strings.HasPrefix(path, "/api/sse/")
}

func ResponseCacher() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only idempotent GET requests are eligible for caching. POST/PUT/DELETE
		// (and "unsafe" GET paths) pass through without any body interception.
		if c.Request.Method != http.MethodGet || !isCacheablePath(c.Request.URL.Path) {
			c.Next()
			return
		}

		key := cacheKey(c)

		defaultCache.mu.RLock()
		cached, exists := defaultCache.items[key]
		defaultCache.mu.RUnlock()

		if exists && time.Now().Before(cached.ExpiresAt) {
			for k, v := range cached.Headers {
				c.Header(k, v)
			}
			c.Data(cached.Status, "application/json; charset=utf-8", []byte(cached.Data))
			c.Abort()
			return
		}

		// Wrap the writer only for the GET that may actually be cached, so
		// other requests do not pay the cost of copying every response body.
		writer := &cacheWriter{body: &strings.Builder{}, ResponseWriter: c.Writer}
		c.Writer = writer

		c.Next()

		if c.Writer.Status() == http.StatusOK {
			defaultCache.mu.Lock()
			defaultCache.items[key] = &cachedResponse{
				Data:      writer.body.String(),
				Status:    c.Writer.Status(),
				Headers:   map[string]string{},
				ExpiresAt: time.Now().Add(defaultCache.ttl),
			}
			defaultCache.keys = append(defaultCache.keys, key)
			if len(defaultCache.keys) > defaultCache.maxSize {
				delete(defaultCache.items, defaultCache.keys[0])
				defaultCache.keys = defaultCache.keys[1:]
			}
			defaultCache.mu.Unlock()
		}
	}
}

type cacheWriter struct {
	gin.ResponseWriter
	body *strings.Builder
}

func (w *cacheWriter) Write(data []byte) (int, error) {
	w.body.Write(data)
	return w.ResponseWriter.Write(data)
}

func (w *cacheWriter) WriteString(s string) (int, error) {
	w.body.WriteString(s)
	return w.ResponseWriter.WriteString(s)
}

func (w *cacheWriter) WriteHeaderNow() {
}
