package knowledge

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"interview-demo/backend/internal/model"
)

func TestHandlerCreateAndListKnowledgeBase(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rag := NewRAGService()
	chunker := NewChunkerManager()
	embedding := NewEmbeddingService(EmbeddingLocal)
	vdb := NewVectorDatabase()

	h := NewHandler(rag, chunker, embedding, vdb)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	body := `{"name": "test-kb", "description": "test description"}`
	c.Request = httptest.NewRequest(http.MethodPost, "/api/knowledge", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.CreateKnowledgeBase(c)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var createResp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &createResp); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	kbID := createResp["id"].(string)
	if kbID == "" {
		t.Fatal("expected non-empty id")
	}

	w2 := httptest.NewRecorder()
	c2, _ := gin.CreateTestContext(w2)
	c2.Request = httptest.NewRequest(http.MethodGet, "/api/knowledge", nil)

	h.ListKnowledgeBases(c2)

	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w2.Code)
	}

	var listResp map[string]interface{}
	if err := json.Unmarshal(w2.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	count := listResp["count"].(float64)
	if count < 1 {
		t.Errorf("expected at least 1 KB, got %f", count)
	}
}

func TestHandlerCreateKBInvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rag := NewRAGService()
	chunker := NewChunkerManager()
	embedding := NewEmbeddingService(EmbeddingLocal)
	vdb := NewVectorDatabase()

	h := NewHandler(rag, chunker, embedding, vdb)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/knowledge", strings.NewReader(`{}`))
	c.Request.Header.Set("Content-Type", "application/json")

	h.CreateKnowledgeBase(c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandlerGetKnowledgeBase(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rag := NewRAGService()
	chunker := NewChunkerManager()
	embedding := NewEmbeddingService(EmbeddingLocal)
	vdb := NewVectorDatabase()

	h := NewHandler(rag, chunker, embedding, vdb)

	kb := rag.CreateKnowledgeBase("get-test", "desc")

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = []gin.Param{{Key: "id", Value: kb.ID}}
	c.Request = httptest.NewRequest(http.MethodGet, "/api/knowledge/"+kb.ID, nil)

	h.KnowledgeBaseDetail(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestHandlerGetNonexistentKB(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rag := NewRAGService()
	chunker := NewChunkerManager()
	embedding := NewEmbeddingService(EmbeddingLocal)
	vdb := NewVectorDatabase()

	h := NewHandler(rag, chunker, embedding, vdb)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = []gin.Param{{Key: "id", Value: "nonexistent"}}
	c.Request = httptest.NewRequest(http.MethodGet, "/api/knowledge/nonexistent", nil)

	h.KnowledgeBaseDetail(c)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestHandlerDeleteKnowledgeBase(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rag := NewRAGService()
	chunker := NewChunkerManager()
	embedding := NewEmbeddingService(EmbeddingLocal)
	vdb := NewVectorDatabase()

	h := NewHandler(rag, chunker, embedding, vdb)

	kb := rag.CreateKnowledgeBase("del-test", "")

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = []gin.Param{{Key: "id", Value: kb.ID}}
	c.Request = httptest.NewRequest(http.MethodDelete, "/api/knowledge/"+kb.ID, nil)

	h.DeleteKnowledgeBase(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	if _, exists := rag.KnowledgeBase(kb.ID); exists {
		t.Error("expected KB to be deleted")
	}
}

func TestHandlerDeleteNonexistentKB(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rag := NewRAGService()
	chunker := NewChunkerManager()
	embedding := NewEmbeddingService(EmbeddingLocal)
	vdb := NewVectorDatabase()

	h := NewHandler(rag, chunker, embedding, vdb)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = []gin.Param{{Key: "id", Value: "nonexistent"}}
	c.Request = httptest.NewRequest(http.MethodDelete, "/api/knowledge/nonexistent", nil)

	h.DeleteKnowledgeBase(c)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestHandlerAddAndGetDocuments(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rag := NewRAGService()
	chunker := NewChunkerManager()
	embedding := NewEmbeddingService(EmbeddingLocal)
	vdb := NewVectorDatabase()

	h := NewHandler(rag, chunker, embedding, vdb)

	kb := rag.CreateKnowledgeBase("doc-test", "")
	vdb.CreateCollectionWithID(kb.ID, "doc-test", 768)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = []gin.Param{{Key: "id", Value: kb.ID}}
	body := `{"title": "test doc", "content": "this is test content for the document"}`
	c.Request = httptest.NewRequest(http.MethodPost, "/api/knowledge/"+kb.ID+"/documents", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.AddDocument(c)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	w2 := httptest.NewRecorder()
	c2, _ := gin.CreateTestContext(w2)
	c2.Params = []gin.Param{{Key: "id", Value: kb.ID}}
	c2.Request = httptest.NewRequest(http.MethodGet, "/api/knowledge/"+kb.ID+"/documents", nil)

	h.KnowledgeBaseDocuments(c2)

	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w2.Code)
	}

	var getResp map[string]interface{}
	if err := json.Unmarshal(w2.Body.Bytes(), &getResp); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	count := getResp["count"].(float64)
	if count < 1 {
		t.Errorf("expected at least 1 document, got %f", count)
	}
}

func TestHandlerAddDocumentNonexistentKB(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rag := NewRAGService()
	chunker := NewChunkerManager()
	embedding := NewEmbeddingService(EmbeddingLocal)
	vdb := NewVectorDatabase()

	h := NewHandler(rag, chunker, embedding, vdb)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = []gin.Param{{Key: "id", Value: "nonexistent"}}
	body := `{"title": "doc", "content": "content"}`
	c.Request = httptest.NewRequest(http.MethodPost, "/api/knowledge/nonexistent/documents", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.AddDocument(c)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestHandlerDeleteDocument(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rag := NewRAGService()
	chunker := NewChunkerManager()
	embedding := NewEmbeddingService(EmbeddingLocal)
	vdb := NewVectorDatabase()

	h := NewHandler(rag, chunker, embedding, vdb)

	kb := rag.CreateKnowledgeBase("del-doc", "")
	doc := rag.AddDocument(kb.ID, model.Document{Title: "doc", Content: "content"})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = []gin.Param{{Key: "id", Value: kb.ID}, {Key: "docId", Value: doc.ID}}
	c.Request = httptest.NewRequest(http.MethodDelete, "/api/knowledge/"+kb.ID+"/documents/"+doc.ID, nil)

	h.DeleteDocument(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestHandlerSearch(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rag := NewRAGService()
	chunker := NewChunkerManager()
	embedding := NewEmbeddingService(EmbeddingLocal)
	vdb := NewVectorDatabase()

	h := NewHandler(rag, chunker, embedding, vdb)

	kb := rag.CreateKnowledgeBase("search", "")
	rag.AddDocument(kb.ID, model.Document{Title: "test", Content: "sunny weather today"})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	body := `{"query": "sunny", "knowledgeBaseId": "` + kb.ID + `", "topK": 5}`
	c.Request = httptest.NewRequest(http.MethodPost, "/api/knowledge/search", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Search(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestHandlerBatchAddDocuments(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rag := NewRAGService()
	chunker := NewChunkerManager()
	embedding := NewEmbeddingService(EmbeddingLocal)
	vdb := NewVectorDatabase()

	h := NewHandler(rag, chunker, embedding, vdb)

	kb := rag.CreateKnowledgeBase("batch", "")
	vdb.CreateCollectionWithID(kb.ID, "batch", 768)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = []gin.Param{{Key: "id", Value: kb.ID}}
	body := `{"documents": [{"title": "doc1", "content": "content1"}, {"title": "doc2", "content": "content2"}]}`
	c.Request = httptest.NewRequest(http.MethodPost, "/api/knowledge/"+kb.ID+"/documents/batch", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.BatchAddDocuments(c)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
}

func newTestHandler() (*Handler, *RAGService, *EmbeddingService, *VectorDatabase) {
	rag := NewRAGService()
	chunker := NewChunkerManager()
	embedding := NewEmbeddingService(EmbeddingLocal)
	vdb := NewVectorDatabase()
	return NewHandler(rag, chunker, embedding, vdb), rag, embedding, vdb
}

func postAddDocument(t *testing.T, h *Handler, kbID, title, content string) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(map[string]string{"title": title, "content": content})
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = []gin.Param{{Key: "id", Value: kbID}}
	c.Request = httptest.NewRequest(http.MethodPost, "/api/knowledge/"+kbID+"/document", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	h.AddDocument(c)
	return w
}

// 单篇添加：只分块一次，向量库复用 RAGService 的 chunk ID
func TestHandlerAddDocumentChunksOnceAndReusesChunkIDs(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, rag, _, vdb := newTestHandler()
	kb := rag.CreateKnowledgeBase("chunk-once", "")
	if _, err := vdb.CreateCollectionWithID(kb.ID, "chunk-once", 768); err != nil {
		t.Fatalf("CreateCollectionWithID: %v", err)
	}

	content := strings.Repeat("alpha beta gamma delta epsilon ", 120)
	w := postAddDocument(t, h, kb.ID, "big doc", content)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Document struct {
			ID string `json:"id"`
		} `json:"document"`
		Chunks int `json:"chunks"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}

	stored := rag.DocumentChunks(kb.ID, resp.Document.ID)
	if len(stored) < 2 {
		t.Fatalf("expected multiple chunks, got %d", len(stored))
	}
	if resp.Chunks != len(stored) {
		t.Fatalf("response chunks %d != stored chunks %d (document may be chunked twice)", resp.Chunks, len(stored))
	}

	col, exists := vdb.Collection(kb.ID)
	if !exists {
		t.Fatal("expected vector collection")
	}
	if len(col.Vectors) != len(stored) {
		t.Fatalf("expected %d vectors, got %d", len(stored), len(col.Vectors))
	}
	ids := make(map[string]bool, len(stored))
	for _, chunk := range stored {
		ids[chunk.ID] = true
	}
	for _, entry := range col.Vectors {
		if entry.Document == nil {
			t.Fatal("vector entry has no document chunk")
		}
		if !ids[entry.Document.ID] {
			t.Errorf("vector chunk ID %q was not produced by RAG chunking", entry.Document.ID)
		}
	}
}

// 向量写入全部失败时必须返回错误状态并在响应中计入失败数
func TestHandlerAddDocumentReportsVectorFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, rag, _, _ := newTestHandler()
	kb := rag.CreateKnowledgeBase("no-collection", "")
	// 故意不创建向量集合，InsertVector 将返回 ErrCollectionNotFound

	w := postAddDocument(t, h, kb.ID, "doc", "short content")
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if resp["success"] != false {
		t.Errorf("expected success=false, got %v", resp["success"])
	}
	if failed, ok := resp["chunksFailed"].(float64); !ok || failed < 1 {
		t.Errorf("expected chunksFailed >= 1, got %v", resp["chunksFailed"])
	}
}

// 部分分块嵌入失败必须显式标记 partial
func TestHandlerAddDocumentMarksPartialEmbeddingFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, rag, embedding, vdb := newTestHandler()
	kb := rag.CreateKnowledgeBase("partial", "")
	if _, err := vdb.CreateCollectionWithID(kb.ID, "partial", 768); err != nil {
		t.Fatalf("CreateCollectionWithID: %v", err)
	}
	embedding.failOn = func(text string) bool { return strings.Contains(text, "MARKER") }

	// 第 1 个 500 字节分块之后放入标记，保证只有一个分块命中失败条件
	content := strings.Repeat("a", 500) + "MARKER" + strings.Repeat("b", 1200)
	w := postAddDocument(t, h, kb.ID, "partial doc", content)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 for partial success, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if resp["partial"] != true {
		t.Errorf("expected partial=true, got %v", resp["partial"])
	}
	if failed, ok := resp["chunksFailed"].(float64); !ok || failed != 1 {
		t.Errorf("expected exactly 1 failed chunk, got %v", resp["chunksFailed"])
	}
	if written, ok := resp["chunksWritten"].(float64); !ok || written < 1 {
		t.Errorf("expected at least 1 written chunk, got %v", resp["chunksWritten"])
	}
}

// 批量添加：部分文档失败也要在响应中显式标记
func TestHandlerBatchAddDocumentsMarksPartialFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, rag, embedding, vdb := newTestHandler()
	kb := rag.CreateKnowledgeBase("batch-partial", "")
	if _, err := vdb.CreateCollectionWithID(kb.ID, "batch-partial", 768); err != nil {
		t.Fatalf("CreateCollectionWithID: %v", err)
	}
	embedding.failOn = func(text string) bool { return strings.Contains(text, "FAILDOC") }

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = []gin.Param{{Key: "id", Value: kb.ID}}
	body := `{"documents": [{"title": "ok", "content": "normal content"}, {"title": "bad", "content": "FAILDOC content"}]}`
	c.Request = httptest.NewRequest(http.MethodPost, "/api/knowledge/"+kb.ID+"/documents/batch", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.BatchAddDocuments(c)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if resp["partial"] != true {
		t.Errorf("expected partial=true, got %v", resp["partial"])
	}
	if failed, ok := resp["failed"].(float64); !ok || failed != 1 {
		t.Errorf("expected 1 failed document, got %v", resp["failed"])
	}
}
