package knowledge

import (
	"fmt"
	"testing"

	"interview-demo/backend/internal/model"
)

func TestCreateAndGetKnowledgeBase(t *testing.T) {
	s := NewRAGService()

	kb := s.CreateKnowledgeBase("test-kb", "test description")
	if kb.ID == "" {
		t.Fatal("expected non-empty ID")
	}
	if kb.Name != "test-kb" {
		t.Errorf("expected name 'test-kb', got %s", kb.Name)
	}

	got, exists := s.KnowledgeBase(kb.ID)
	if !exists {
		t.Fatal("expected knowledge base to exist")
	}
	if got.Name != "test-kb" {
		t.Errorf("expected name 'test-kb', got %s", got.Name)
	}
}

func TestGetNonexistentKnowledgeBase(t *testing.T) {
	s := NewRAGService()
	_, exists := s.KnowledgeBase("nonexistent")
	if exists {
		t.Fatal("expected nonexistent KB to return false")
	}
}

func TestListKnowledgeBases(t *testing.T) {
	s := NewRAGService()
	s.CreateKnowledgeBase("kb1", "")
	s.CreateKnowledgeBase("kb2", "")

	list := s.ListKnowledgeBases()
	if len(list) != 2 {
		t.Fatalf("expected 2 KBs, got %d", len(list))
	}
}

func TestDeleteKnowledgeBase(t *testing.T) {
	s := NewRAGService()
	kb := s.CreateKnowledgeBase("delete-me", "")

	deleted := s.DeleteKnowledgeBase(kb.ID)
	if !deleted {
		t.Fatal("expected delete to succeed")
	}
	if s.DeleteKnowledgeBase("nonexistent") {
		t.Fatal("expected delete of nonexistent to fail")
	}
}

func TestAddAndGetDocument(t *testing.T) {
	s := NewRAGService()
	kb := s.CreateKnowledgeBase("docs", "")

	doc := s.AddDocument(kb.ID, model.Document{
		Title:   "test doc",
		Content: "this is test content for the document",
	})
	if doc.ID == "" {
		t.Fatal("expected non-empty document ID")
	}

	docs := s.Documents(kb.ID)
	if len(docs) != 1 {
		t.Fatalf("expected 1 document, got %d", len(docs))
	}
}

func TestDeleteDocument(t *testing.T) {
	s := NewRAGService()
	kb := s.CreateKnowledgeBase("del-doc", "")
	doc := s.AddDocument(kb.ID, model.Document{Title: "doc", Content: "content"})

	if !s.DeleteDocument(kb.ID, doc.ID) {
		t.Fatal("expected delete to succeed")
	}
	if s.DeleteDocument(kb.ID, "nonexistent") {
		t.Fatal("expected delete of nonexistent to fail")
	}
}

func TestSearch(t *testing.T) {
	s := NewRAGService()
	kb := s.CreateKnowledgeBase("search", "")
	s.AddDocument(kb.ID, model.Document{Title: "weather", Content: "today is sunny and warm"})
	s.AddDocument(kb.ID, model.Document{Title: "news", Content: "breaking news alert"})

	results := s.Search("sunny", kb.ID, 5)
	if len(results.Results) == 0 {
		t.Fatal("expected search results")
	}
}

func TestSearchAcrossAll(t *testing.T) {
	s := NewRAGService()
	kb1 := s.CreateKnowledgeBase("kb1", "")
	kb2 := s.CreateKnowledgeBase("kb2", "")
	s.AddDocument(kb1.ID, model.Document{Title: "doc1", Content: "alpha content"})
	s.AddDocument(kb2.ID, model.Document{Title: "doc2", Content: "beta content"})

	results := s.Search("alpha", "", 5)
	if len(results.Results) == 0 {
		t.Fatal("expected cross-KB search results")
	}
}

func TestGetContextForQuery(t *testing.T) {
	s := NewRAGService()
	kb := s.CreateKnowledgeBase("ctx", "")
	s.AddDocument(kb.ID, model.Document{Title: "info", Content: "relevant information here"})

	ctx := s.ContextForQuery("relevant", kb.ID)
	if ctx == "" {
		t.Fatal("expected non-empty context")
	}
	if !contains(ctx, "relevant") {
		t.Errorf("expected context to contain 'relevant', got %s", ctx)
	}

	empty := s.ContextForQuery("zzzzz", kb.ID)
	if empty != "" {
		t.Fatal("expected empty context for no match")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && containsSubstring(s, substr)
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestGenerateSimpleEmbedding(t *testing.T) {
	s := NewRAGService()
	embed := s.generateSimpleEmbedding("test text")
	if len(embed) != 100 {
		t.Errorf("expected 100-dim embedding, got %d", len(embed))
	}
	// Should be normalized
	norm := 0.0
	for _, v := range embed {
		norm += v * v
	}
	if norm < 0.99 || norm > 1.01 {
		t.Errorf("expected normalized vector (norm~1), got %f", norm)
	}
}

func TestCalculateSimilarity(t *testing.T) {
	s := NewRAGService()
	sim := s.calculateSimilarity("hello world", "hello world")
	if sim < 0.99 {
		t.Errorf("expected high similarity for same text, got %f", sim)
	}

	sim2 := s.calculateSimilarity("hello world", "zzzzzzz")
	if sim2 < 0 {
		t.Errorf("expected non-negative similarity, got %f", sim2)
	}
}

// 检索必须受 topK 限制且按分数降序返回，同时文档元信息通过 O(1) 索引补全
func TestSearchRespectsTopKAndOrder(t *testing.T) {
	s := NewRAGService()
	kb := s.CreateKnowledgeBase("topk", "")
	for i := 0; i < 10; i++ {
		s.AddDocument(kb.ID, model.Document{
			Title:   fmt.Sprintf("doc-%02d", i),
			Content: "querytoken common",
		})
	}

	const topK = 3
	response := s.Search("querytoken", kb.ID, topK)
	if len(response.Results) != topK {
		t.Fatalf("expected exactly %d results, got %d", topK, len(response.Results))
	}
	for i := 1; i < len(response.Results); i++ {
		if response.Results[i-1].Score < response.Results[i].Score {
			t.Fatalf("results not sorted descending: %f < %f",
				response.Results[i-1].Score, response.Results[i].Score)
		}
	}
	for _, result := range response.Results {
		if result.DocTitle == "" {
			t.Error("expected DocTitle to be resolved via document index")
		}
	}
}

// topK 大于候选数时不应越界
func TestSearchTopKLargerThanCandidates(t *testing.T) {
	s := NewRAGService()
	kb := s.CreateKnowledgeBase("topk-large", "")
	s.AddDocument(kb.ID, model.Document{Title: "one", Content: "querytoken content"})

	response := s.Search("querytoken", kb.ID, 100)
	if len(response.Results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(response.Results))
	}
}

// 文档删除后 O(1) 索引同步清理
func TestFindDocumentUsesIndexAndCleansOnDelete(t *testing.T) {
	s := NewRAGService()
	kb := s.CreateKnowledgeBase("index", "")
	doc := s.AddDocument(kb.ID, model.Document{Title: "indexed", Content: "querytoken"})

	got, exists := s.findDocument(doc.ID)
	if !exists || got.Title != "indexed" {
		t.Fatalf("expected indexed document, got %q exists=%v", got.Title, exists)
	}

	if !s.DeleteDocument(kb.ID, doc.ID) {
		t.Fatal("expected delete to succeed")
	}
	if _, exists := s.findDocument(doc.ID); exists {
		t.Fatal("expected document removed from index after delete")
	}
}

// keywordScore 接收调用方预计算的小写 token
func TestKeywordScoreWithLowercasedTokens(t *testing.T) {
	s := NewRAGService()
	if score := s.keywordScore([]string{"hello", "world"}, "HELLO there WORLD"); score != 1 {
		t.Errorf("expected score 1, got %f", score)
	}
	if score := s.keywordScore(nil, "anything"); score != 0 {
		t.Errorf("expected score 0 for empty tokens, got %f", score)
	}
}
