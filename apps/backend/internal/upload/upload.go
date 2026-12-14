package upload

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// 服务端硬上限，防止超大会话/超大分片放大内存与磁盘压力。
var (
	maxUploadFileSize  = int64(2) << 30  // 2 GiB
	maxUploadChunkSize = int64(64) << 20 // 64 MiB
	maxUploadChunks    = 10000
	multipartOverhead  = int64(1) << 20 // 表单字段与 multipart 头预留 1 MiB
)

const sessionsSaveInterval = time.Second

var (
	uploadSessions  = sync.Map{}
	uploadDir       = "uploads"
	sessionsFile    = "uploads/sessions.json"
	cleanupOnce     sync.Once
	uploadInitOnce  sync.Once
	sessionSaveMu   sync.Mutex
	sessionSaveOnce sync.Once
	sessionsDirty   bool
)

func ensureUploadInit() {
	uploadInitOnce.Do(func() {
		os.MkdirAll(uploadDir, 0755)
		loadSessions()
		startCleanup()
	})
}

type UploadSession struct {
	mu          sync.RWMutex
	ID          string       `json:"id"`
	Filename    string       `json:"filename"`
	FileSize    int64        `json:"fileSize"`
	ChunkSize   int64        `json:"chunkSize"`
	TotalChunks int          `json:"totalChunks"`
	Received    map[int]bool `json:"received"`
	FileHash    string       `json:"fileHash"`
	CreatedAt   time.Time    `json:"createdAt"`
}

type sessionSnapshot struct {
	ID          string       `json:"id"`
	Filename    string       `json:"filename"`
	FileSize    int64        `json:"fileSize"`
	ChunkSize   int64        `json:"chunkSize"`
	TotalChunks int          `json:"totalChunks"`
	Received    map[int]bool `json:"received"`
	FileHash    string       `json:"fileHash"`
	CreatedAt   time.Time    `json:"createdAt"`
}

// saveSessions 只标记脏数据；后台按固定间隔合并写一个周期内的全部变更，
// 避免每个分片都全量序列化 sessions.json。
func saveSessions() {
	sessionSaveMu.Lock()
	sessionsDirty = true
	sessionSaveMu.Unlock()

	sessionSaveOnce.Do(func() {
		go func() {
			ticker := time.NewTicker(sessionsSaveInterval)
			defer ticker.Stop()
			for range ticker.C {
				flushSessionsIfDirty()
			}
		}()
	})
}

// flushSessionsIfDirty 在测试或退出前可显式触发落盘；正常情况下由后台 goroutine 调用。
func flushSessionsIfDirty() {
	sessionSaveMu.Lock()
	if !sessionsDirty {
		sessionSaveMu.Unlock()
		return
	}
	sessionsDirty = false
	sessionSaveMu.Unlock()

	saveSessionsSnapshot()
}

func saveSessionsSnapshot() {
	snapshots := make(map[string]*sessionSnapshot)
	uploadSessions.Range(func(key, val interface{}) bool {
		session := val.(*UploadSession)
		session.mu.RLock()
		recv := make(map[int]bool, len(session.Received))
		for k, v := range session.Received {
			recv[k] = v
		}
		snapshots[key.(string)] = &sessionSnapshot{
			ID:          session.ID,
			Filename:    session.Filename,
			FileSize:    session.FileSize,
			ChunkSize:   session.ChunkSize,
			TotalChunks: session.TotalChunks,
			Received:    recv,
			FileHash:    session.FileHash,
			CreatedAt:   session.CreatedAt,
		}
		session.mu.RUnlock()
		return true
	})

	raw, err := json.Marshal(snapshots)
	if err != nil {
		log.Printf("marshal sessions: %v", err)
		return
	}
	tmp, err := os.CreateTemp(filepath.Dir(sessionsFile), ".sessions-*.json")
	if err != nil {
		log.Printf("create sessions temp file: %v", err)
		return
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		log.Printf("write sessions temp file: %v", err)
		return
	}
	if err := tmp.Chmod(0644); err != nil {
		tmp.Close()
		log.Printf("chmod sessions temp file: %v", err)
		return
	}
	if err := tmp.Close(); err != nil {
		log.Printf("close sessions temp file: %v", err)
		return
	}
	if err := os.Rename(tmpName, sessionsFile); err != nil {
		log.Printf("replace sessions file: %v", err)
	}
}

func loadSessions() {
	raw, err := os.ReadFile(sessionsFile)
	if err != nil {
		return
	}
	var data map[string]*UploadSession
	if err := json.Unmarshal(raw, &data); err != nil {
		return
	}
	for k, v := range data {
		uploadSessions.Store(k, v)
	}
}

func startCleanup() {
	cleanupOnce.Do(func() {
		go func() {
			for {
				time.Sleep(10 * time.Minute)
				now := time.Now()
				uploadSessions.Range(func(key, val interface{}) bool {
					session := val.(*UploadSession)
					if now.After(session.CreatedAt.Add(30 * time.Minute)) {
						chunkDir := filepath.Join(uploadDir, session.ID)
						os.RemoveAll(chunkDir)
						uploadSessions.Delete(key)
					}
					return true
				})
				saveSessions()
			}
		}()
	})
}

type InitUploadRequest struct {
	Filename    string `json:"filename" binding:"required"`
	FileSize    int64  `json:"fileSize" binding:"required"`
	ChunkSize   int64  `json:"chunkSize" binding:"required"`
	TotalChunks int    `json:"totalChunks" binding:"required"`
	FileHash    string `json:"fileHash"`
}

type CompleteUploadRequest struct {
	UploadID string `json:"uploadId" binding:"required"`
}

// InitUpload  godoc
// @Summary     初始化分片上传
// @Description 创建新的分片上传会话，返回 uploadId 用于后续分片上传
// @Tags        演示
// @Accept      json
// @Produce     json
// @Security    Bearer
// @Param       body body     InitUploadRequest true "初始化请求"
// @Success     200  {object} map[string]interface{}
// @Failure     400  {object} map[string]interface{}
// @Failure     500  {object} map[string]interface{}
// @Router      /upload/init [post]
func InitUpload(c *gin.Context) {
	ensureUploadInit()
	var req InitUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	filename := sanitizeFilename(req.Filename)
	if req.FileSize <= 0 || req.FileSize > maxUploadFileSize ||
		req.ChunkSize <= 0 || req.ChunkSize > maxUploadChunkSize ||
		req.TotalChunks <= 0 || req.TotalChunks > maxUploadChunks {
		c.JSON(http.StatusBadRequest, gin.H{"error": "upload size exceeds server limit"})
		return
	}

	id := fmt.Sprintf("upload_%d", time.Now().UnixNano())
	if _, err := safeUploadPath(filepath.Join(id, "chunk_0")); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid upload id"})
		return
	}
	if _, err := safeUploadPath(fmt.Sprintf("%s_%s", id, filename)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid filename"})
		return
	}

	session := &UploadSession{
		ID:          id,
		Filename:    filename,
		FileSize:    req.FileSize,
		ChunkSize:   req.ChunkSize,
		TotalChunks: req.TotalChunks,
		Received:    make(map[int]bool),
		FileHash:    req.FileHash,
		CreatedAt:   time.Now(),
	}

	chunkDir := filepath.Join(uploadDir, id)
	if err := os.MkdirAll(chunkDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create chunk directory"})
		return
	}

	uploadSessions.Store(id, session)
	saveSessions()

	c.JSON(http.StatusOK, gin.H{"uploadId": id})
}

// GetUploadStatus  godoc
// @Summary     查询上传状态
// @Description 查询指定上传会话的进度和已接收分片列表
// @Tags        演示
// @Produce     json
// @Security    Bearer
// @Param       uploadId path string true "上传会话 ID"
// @Success     200 {object} map[string]interface{}
// @Failure     404 {object} map[string]interface{}
// @Router      /upload/status/{uploadId} [get]
func UploadStatus(c *gin.Context) {
	ensureUploadInit()
	uploadID := c.Param("uploadId")
	val, ok := uploadSessions.Load(uploadID)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "upload session not found"})
		return
	}
	session := val.(*UploadSession)
	session.mu.RLock()
	received := make([]int, 0, len(session.Received))
	for i := 0; i < session.TotalChunks; i++ {
		if session.Received[i] {
			received = append(received, i)
		}
	}
	session.mu.RUnlock()

	c.JSON(http.StatusOK, gin.H{
		"uploadId":      session.ID,
		"filename":      session.Filename,
		"fileSize":      session.FileSize,
		"chunkSize":     session.ChunkSize,
		"totalChunks":   session.TotalChunks,
		"received":      received,
		"receivedCount": len(received),
		"fileHash":      session.FileHash,
		"createdAt":     session.CreatedAt,
	})
}

func sanitizeFilename(name string) string {
	cleaned := filepath.Base(filepath.Clean(strings.TrimSpace(name)))
	cleaned = strings.ReplaceAll(cleaned, "\x00", "")
	if cleaned == "" || cleaned == "." || cleaned == ".." || cleaned == string(os.PathSeparator) {
		return "unnamed_file"
	}
	// Windows 特別字符统一替换，避免构造出非法或带语义的路径片段。
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(`\/:*?"<>|`, r) {
			return '_'
		}
		return r
	}, cleaned)
}

func validUploadID(id string) bool {
	if id == "" {
		return false
	}
	for _, r := range id {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' {
			continue
		}
		return false
	}
	return true
}

// safeUploadPath 确保最终绝对路径仍位于 uploadDir 内，防止文件名或 uploadId 穿越目录。
func safeUploadPath(name string) (string, error) {
	root, err := filepath.Abs(uploadDir)
	if err != nil {
		return "", err
	}
	target := filepath.Join(root, name)
	rel, err := filepath.Rel(root, target)
	if err != nil || rel == ".." || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("path escapes upload directory: %s", name)
	}
	return target, nil
}

// DownloadUpload  godoc
// @Summary     下载已上传文件
// @Description 根据 uploadId 下载已合并的完整文件
// @Tags        演示
// @Produce     application/octet-stream
// @Param       uploadId path string true "上传会话 ID"
// @Success     200
// @Failure     404 {object} map[string]interface{}
// @Router      /upload/download/{uploadId} [get]
func DownloadUpload(c *gin.Context) {
	ensureUploadInit()
	uploadID := c.Param("uploadId")
	val, ok := uploadSessions.Load(uploadID)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "upload session not found"})
		return
	}
	session := val.(*UploadSession)
	session.mu.RLock()
	filename := session.Filename
	session.mu.RUnlock()
	safeName := sanitizeFilename(filename)

	filePath, err := safeUploadPath(fmt.Sprintf("%s_%s", uploadID, safeName))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid filename"})
		return
	}
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return
	}

	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, safeName))
	c.Header("Content-Type", "application/octet-stream")
	c.File(filePath)
}

// ListUploadSessions  godoc
// @Summary     列出上传会话
// @Description 返回当前所有活跃的上传会话列表
// @Tags        演示
// @Produce     json
// @Security    Bearer
// @Success     200 {object} map[string]interface{}
// @Router      /upload/sessions [get]
func ListUploadSessions(c *gin.Context) {
	ensureUploadInit()
	var sessions []map[string]interface{}
	uploadSessions.Range(func(key, val interface{}) bool {
		session := val.(*UploadSession)
		session.mu.RLock()
		sessions = append(sessions, map[string]interface{}{
			"uploadId":      session.ID,
			"filename":      session.Filename,
			"fileSize":      session.FileSize,
			"totalChunks":   session.TotalChunks,
			"receivedCount": len(session.Received),
			"createdAt":     session.CreatedAt,
		})
		session.mu.RUnlock()
		return true
	})
	if sessions == nil {
		sessions = []map[string]interface{}{}
	}
	c.JSON(http.StatusOK, gin.H{"sessions": sessions})
}

// UploadChunk  godoc
// @Summary     上传分片
// @Description 上传单个文件分片（multipart/form-data），含 SHA256 哈希校验
// @Tags        演示
// @Accept      multipart/form-data
// @Produce     json
// @Security    Bearer
// @Param       uploadId   formData string true "上传会话 ID"
// @Param       chunkIndex formData int    true "分片索引"
// @Param       hash      formData string true "分片 SHA256 哈希"
// @Param       chunk     formData file   true "分片文件内容"
// @Success     200 {object} map[string]interface{}
// @Failure     400 {object} map[string]interface{}
// @Failure     404 {object} map[string]interface{}
// @Failure     500 {object} map[string]interface{}
// @Router      /upload/chunk [post]
func UploadChunk(c *gin.Context) {
	ensureUploadInit()

	// multipart 解析前限制整个请求体，避免无上限读取到内存/临时文件。
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadChunkSize+multipartOverhead)
	if err := c.Request.ParseMultipartForm(maxUploadChunkSize + multipartOverhead); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request too large or invalid multipart form"})
		return
	}

	uploadID := c.PostForm("uploadId")
	chunkIndexStr := c.PostForm("chunkIndex")
	hash := c.PostForm("hash")

	chunkIndex, err := strconv.Atoi(chunkIndexStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chunk index"})
		return
	}

	val, ok := uploadSessions.Load(uploadID)
	if !ok || !validUploadID(uploadID) {
		c.JSON(http.StatusNotFound, gin.H{"error": "upload session not found"})
		return
	}
	session := val.(*UploadSession)
	session.mu.RLock()
	totalChunks := session.TotalChunks
	session.mu.RUnlock()
	if chunkIndex < 0 || chunkIndex >= totalChunks {
		c.JSON(http.StatusBadRequest, gin.H{"error": "chunk index out of range"})
		return
	}

	if hash == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing hash"})
		return
	}

	file, _, err := c.Request.FormFile("chunk")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing chunk file"})
		return
	}
	defer file.Close()

	chunkPath, err := safeUploadPath(filepath.Join(uploadID, fmt.Sprintf("chunk_%d", chunkIndex)))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid upload id"})
		return
	}
	chunkDir := filepath.Dir(chunkPath)
	if err := os.MkdirAll(chunkDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create chunk directory"})
		return
	}

	// 流式写入临时文件并同步计算哈希，内存中只保留固定大小缓冲区。
	tmp, err := os.CreateTemp(chunkDir, ".chunk-*")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create chunk file"})
		return
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	hasher := sha256.New()
	written, err := io.Copy(io.MultiWriter(tmp, hasher), io.LimitReader(file, maxUploadChunkSize+1))
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "chunk too large"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read chunk"})
		}
		tmp.Close()
		return
	}
	if written > maxUploadChunkSize {
		tmp.Close()
		c.JSON(http.StatusBadRequest, gin.H{"error": "chunk too large"})
		return
	}
	if err := tmp.Close(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save chunk"})
		return
	}

	serverHashStr := hex.EncodeToString(hasher.Sum(nil))
	if serverHashStr != hash {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":      "hash mismatch",
			"expected":   hash,
			"computed":   serverHashStr,
			"chunkIndex": chunkIndex,
		})
		return
	}
	if err := os.Rename(tmpName, chunkPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save chunk"})
		return
	}

	session.mu.Lock()
	session.Received[chunkIndex] = true
	received := len(session.Received)
	session.mu.Unlock()
	saveSessions()

	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"chunkIndex": chunkIndex,
		"received":   received,
		"total":      totalChunks,
	})
}

// CompleteUpload  godoc
// @Summary     完成分片上传
// @Description 合并所有已上传分片为完整文件，验证文件完整性
// @Tags        演示
// @Accept      json
// @Produce     json
// @Security    Bearer
// @Param       body body     CompleteUploadRequest true "完成请求"
// @Success     200  {object} map[string]interface{}
// @Failure     400  {object} map[string]interface{}
// @Failure     404  {object} map[string]interface{}
// @Failure     500  {object} map[string]interface{}
// @Router      /upload/complete [post]
func CompleteUpload(c *gin.Context) {
	ensureUploadInit()
	var req CompleteUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	val, ok := uploadSessions.Load(req.UploadID)
	if !ok || !validUploadID(req.UploadID) {
		c.JSON(http.StatusNotFound, gin.H{"error": "upload session not found"})
		return
	}
	session := val.(*UploadSession)
	session.mu.RLock()
	totalChunks := session.TotalChunks
	fileHashExpected := session.FileHash
	fileSize := session.FileSize
	filename := session.Filename
	receivedCount := len(session.Received)
	if receivedCount != totalChunks {
		missing := make([]int, 0, totalChunks-receivedCount)
		for i := 0; i < totalChunks; i++ {
			if !session.Received[i] {
				missing = append(missing, i)
			}
		}
		session.mu.RUnlock()
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "not all chunks received",
			"missing": missing,
		})
		return
	}
	session.mu.RUnlock()

	// 合并前再次净化文件名，并校验最终绝对路径仍在 uploadDir 内。
	safeName := sanitizeFilename(filename)
	chunkDir, err := safeUploadPath(req.UploadID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid upload id"})
		return
	}
	outputName := fmt.Sprintf("%s_%s", req.UploadID, safeName)
	outputPath, err := safeUploadPath(outputName)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid filename"})
		return
	}

	// 先写临时文件，再原子替换，避免失败时留下半成品。
	outFile, err := os.CreateTemp(uploadDir, ".merge-*")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create output file"})
		return
	}
	tmpName := outFile.Name()
	defer os.Remove(tmpName)

	hasher := sha256.New()
	multiWriter := io.MultiWriter(outFile, hasher)
	mergeFailed := func(message string) {
		outFile.Close()
		c.JSON(http.StatusInternalServerError, gin.H{"error": message})
	}

	for i := 0; i < totalChunks; i++ {
		chunkPath, err := safeUploadPath(filepath.Join(req.UploadID, fmt.Sprintf("chunk_%d", i)))
		if err != nil {
			mergeFailed("invalid chunk path")
			return
		}
		chunkFile, err := os.Open(chunkPath)
		if err != nil {
			outFile.Close()
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to read chunk %d", i)})
			return
		}
		_, err = io.Copy(multiWriter, chunkFile)
		chunkFile.Close()
		if err != nil {
			mergeFailed("failed to write merged data")
			return
		}
	}
	if err := outFile.Close(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to close output file"})
		return
	}

	fileHash := hex.EncodeToString(hasher.Sum(nil))
	integrityOK := fileHashExpected == "" || fileHashExpected == fileHash
	if err := os.Rename(tmpName, outputPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save merged file"})
		return
	}
	os.RemoveAll(chunkDir)
	saveSessions()

	c.JSON(http.StatusOK, gin.H{
		"success":     true,
		"fileHash":    fileHash,
		"expected":    fileHashExpected,
		"integrityOK": integrityOK,
		"fileSize":    fileSize,
		"filename":    safeName,
	})
}
