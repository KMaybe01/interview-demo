package knowledge

import (
	"container/heap"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"interview-demo/backend/internal/model"
)

type RAGService struct {
	knowledgeBases map[string]*model.KnowledgeBase
	documents      map[string][]model.Document
	// docIndex 是文档 ID 到文档的 O(1) 索引，避免 findDocument 线性扫描全部知识库。
	docIndex map[string]model.Document
	chunks   map[string][]model.DocumentChunk
	mu       sync.RWMutex
}

func NewRAGService() *RAGService {
	return &RAGService{
		knowledgeBases: make(map[string]*model.KnowledgeBase),
		documents:      make(map[string][]model.Document),
		docIndex:       make(map[string]model.Document),
		chunks:         make(map[string][]model.DocumentChunk),
	}
}

func (s *RAGService) CreateKnowledgeBase(name, description string) model.KnowledgeBase {
	s.mu.Lock()
	defer s.mu.Unlock()

	kb := model.KnowledgeBase{
		ID:          uuid.New().String(),
		Name:        name,
		Description: description,
		DocCount:    0,
		ChunkCount:  0,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	s.knowledgeBases[kb.ID] = &kb
	s.documents[kb.ID] = []model.Document{}
	s.chunks[kb.ID] = []model.DocumentChunk{}

	return kb
}

func (s *RAGService) KnowledgeBase(id string) (*model.KnowledgeBase, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	kb, exists := s.knowledgeBases[id]
	return kb, exists
}

func (s *RAGService) ListKnowledgeBases() []model.KnowledgeBase {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []model.KnowledgeBase
	for _, kb := range s.knowledgeBases {
		result = append(result, *kb)
	}
	return result
}

func (s *RAGService) DeleteKnowledgeBase(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.knowledgeBases[id]; !exists {
		return false
	}

	// 同步移除该知识库下文档的 O(1) 索引项
	for _, doc := range s.documents[id] {
		delete(s.docIndex, doc.ID)
	}

	delete(s.knowledgeBases, id)
	delete(s.documents, id)
	delete(s.chunks, id)
	return true
}

func (s *RAGService) AddDocument(kbID string, doc model.Document) model.Document {
	s.mu.Lock()
	defer s.mu.Unlock()

	doc.ID = uuid.New().String()
	doc.CreatedAt = time.Now()
	doc.UpdatedAt = time.Now()

	s.documents[kbID] = append(s.documents[kbID], doc)
	s.docIndex[doc.ID] = doc

	newChunks := s.chunkDocument(doc)
	s.chunks[kbID] = append(s.chunks[kbID], newChunks...)

	if kb, exists := s.knowledgeBases[kbID]; exists {
		kb.DocCount++
		kb.ChunkCount += len(newChunks)
		kb.UpdatedAt = time.Now()
	}

	return doc
}

func (s *RAGService) Documents(kbID string) []model.Document {
	s.mu.RLock()
	defer s.mu.RUnlock()

	docs := s.documents[kbID]
	if docs == nil {
		return []model.Document{}
	}
	return docs
}

// DocumentChunks 返回指定知识库中某文档的所有分块
func (s *RAGService) DocumentChunks(kbID, docID string) []model.DocumentChunk {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []model.DocumentChunk
	for _, chunk := range s.chunks[kbID] {
		if chunk.DocumentID == docID {
			result = append(result, chunk)
		}
	}
	return result
}

func (s *RAGService) DeleteDocument(kbID, docID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	docs := s.documents[kbID]
	for i, doc := range docs {
		if doc.ID == docID {
			s.documents[kbID] = append(docs[:i], docs[i+1:]...)
			delete(s.docIndex, docID)
			s.deleteChunksByDoc(kbID, docID)
			return true
		}
	}
	return false
}

func (s *RAGService) Search(query string, kbID string, topK int) model.SearchResponse {
	return s.HybridSearch(query, kbID, topK, false)
}

// scoredChunk 是带有相似度分数的分块快照，检索计算全部基于快照完成。
type scoredChunk struct {
	chunk model.DocumentChunk
	score float64
}

// topKHeap 是有界堆，只保留分数最高的 topK 个元素。
// 内部采用最小堆语义（堆顶是当前保留集合中分数最低者），
// 这样当新元素优于堆顶时可以 O(1) 替换，整体复杂度 O(N log K)，
// 避免对全量结果做 sort.Slice（O(N log N)）。
type topKHeap []scoredChunk

func (h topKHeap) Len() int           { return len(h) }
func (h topKHeap) Less(i, j int) bool { return h[i].score < h[j].score }
func (h topKHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *topKHeap) Push(x interface{}) {
	*h = append(*h, x.(scoredChunk))
}

func (h *topKHeap) Pop() interface{} {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

// snapshotChunks 在锁内只复制必要的分块快照，embeddings/相似度计算在锁外进行。
func (s *RAGService) snapshotChunks(kbID string) []model.DocumentChunk {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if kbID != "" {
		return append([]model.DocumentChunk(nil), s.chunks[kbID]...)
	}

	var all []model.DocumentChunk
	for _, chunks := range s.chunks {
		all = append(all, chunks...)
	}
	return all
}

func (s *RAGService) HybridSearch(query string, kbID string, topK int, useHybrid bool) model.SearchResponse {
	if topK <= 0 {
		topK = 5
	}

	// 锁内只复制快照；后续 embedding/打分/排序全部在锁外完成
	allChunks := s.snapshotChunks(kbID)
	if len(allChunks) == 0 {
		return model.SearchResponse{}
	}

	if useHybrid {
		return s.rrfSearch(query, allChunks, topK)
	}

	// query embedding 只计算一次
	queryVec := s.generateSimpleEmbedding(query)

	h := &topKHeap{}
	heap.Init(h)
	for _, chunk := range allChunks {
		chunkVec := chunk.Embedding
		if len(chunkVec) == 0 {
			chunkVec = s.generateSimpleEmbedding(chunk.Content)
		}
		score := Cosine(queryVec, chunkVec)
		if score <= 0.1 {
			continue
		}

		item := scoredChunk{chunk: chunk, score: score}
		if h.Len() < topK {
			heap.Push(h, item)
		} else if item.score > (*h)[0].score {
			(*h)[0] = item
			heap.Fix(h, 0)
		}
	}

	// 最小堆依次弹出为升序，反转为分数降序
	items := make([]scoredChunk, 0, h.Len())
	for h.Len() > 0 {
		items = append(items, heap.Pop(h).(scoredChunk))
	}
	for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
		items[i], items[j] = items[j], items[i]
	}

	return model.SearchResponse{Results: s.buildSearchResults(items)}
}

// buildSearchResults 将打分后的分块转换为搜索结果（文档元信息走 O(1) 索引）。
func (s *RAGService) buildSearchResults(items []scoredChunk) []model.SearchResult {
	var results []model.SearchResult
	for _, item := range items {
		docTitle, docSource := "", ""
		if doc, exists := s.findDocument(item.chunk.DocumentID); exists {
			docTitle, docSource = doc.Title, doc.Source
		}
		results = append(results, model.SearchResult{
			Chunk:     item.chunk,
			Score:     item.score,
			DocTitle:  docTitle,
			DocSource: docSource,
		})
	}
	return results
}

func (s *RAGService) rrfSearch(query string, chunks []model.DocumentChunk, topK int) model.SearchResponse {
	queryTokens := tokenizeForEmbedding(query)
	// 预计算小写 query token，避免每个 chunk 内重复 ToLower
	queryTokensLower := make([]string, len(queryTokens))
	for i, token := range queryTokens {
		queryTokensLower[i] = strings.ToLower(token)
	}
	queryVec := s.generateSimpleEmbedding(query)

	type rankPair struct {
		chunk model.DocumentChunk
		score float64
	}
	keywordResults := make([]rankPair, 0, len(chunks))
	vectorResults := make([]rankPair, 0, len(chunks))

	for _, chunk := range chunks {
		if kwScore := s.keywordScore(queryTokensLower, chunk.Content); kwScore > 0 {
			keywordResults = append(keywordResults, rankPair{chunk, kwScore})
		}

		chunkEmbed := chunk.Embedding
		if len(chunkEmbed) == 0 {
			chunkEmbed = s.generateSimpleEmbedding(chunk.Content)
		}
		if vecScore := Cosine(queryVec, chunkEmbed); vecScore > 0.1 {
			vectorResults = append(vectorResults, rankPair{chunk, vecScore})
		}
	}

	sort.Slice(keywordResults, func(i, j int) bool {
		return keywordResults[i].score > keywordResults[j].score
	})
	sort.Slice(vectorResults, func(i, j int) bool {
		return vectorResults[i].score > vectorResults[j].score
	})

	const rrfK = 60.0
	chunkID := func(c model.DocumentChunk) string { return c.ID }

	keywordRanks := make(map[string]int)
	for i, r := range keywordResults {
		keywordRanks[chunkID(r.chunk)] = i + 1
	}
	vectorRanks := make(map[string]int)
	for i, r := range vectorResults {
		vectorRanks[chunkID(r.chunk)] = i + 1
	}

	seen := make(map[string]bool)
	type rrfItem struct {
		chunk model.DocumentChunk
		score float64
	}

	var fused []rrfItem
	for _, r := range keywordResults {
		cid := chunkID(r.chunk)
		if seen[cid] {
			continue
		}
		seen[cid] = true
		rrfScore := 1.0 / (rrfK + float64(keywordRanks[cid]))
		if vr, ok := vectorRanks[cid]; ok {
			rrfScore += 1.0 / (rrfK + float64(vr))
		}
		fused = append(fused, rrfItem{r.chunk, rrfScore})
	}
	for _, r := range vectorResults {
		cid := chunkID(r.chunk)
		if seen[cid] {
			continue
		}
		seen[cid] = true
		rrfScore := 1.0 / (rrfK + float64(vectorRanks[cid]))
		fused = append(fused, rrfItem{r.chunk, rrfScore})
	}

	sort.Slice(fused, func(i, j int) bool {
		return fused[i].score > fused[j].score
	})

	if topK > len(fused) {
		topK = len(fused)
	}

	items := make([]scoredChunk, 0, topK)
	for i := 0; i < topK; i++ {
		items = append(items, scoredChunk{chunk: fused[i].chunk, score: fused[i].score})
	}

	return model.SearchResponse{Results: s.buildSearchResults(items)}
}

// keywordScore 计算关键词命中率。queryTokensLower 由调用方预计算为小写，
// 避免对每个 chunk 重复执行 strings.ToLower(token)。
func (s *RAGService) keywordScore(queryTokensLower []string, content string) float64 {
	if len(queryTokensLower) == 0 {
		return 0
	}
	contentLower := strings.ToLower(content)
	matched := 0
	for _, token := range queryTokensLower {
		if strings.Contains(contentLower, token) {
			matched++
		}
	}
	return float64(matched) / float64(len(queryTokensLower))
}

func (s *RAGService) chunkDocument(doc model.Document) []model.DocumentChunk {
	var chunks []model.DocumentChunk
	content := doc.Content
	chunkSize := 500
	overlap := 50

	for i := 0; i < len(content); i += chunkSize - overlap {
		end := i + chunkSize
		if end > len(content) {
			end = len(content)
		}

		chunk := model.DocumentChunk{
			ID:         uuid.New().String(),
			DocumentID: doc.ID,
			Content:    content[i:end],
			ChunkIndex: len(chunks),
			Metadata: map[string]interface{}{
				"start": i,
				"end":   end,
			},
		}

		chunk.Embedding = s.generateSimpleEmbedding(chunk.Content)

		chunks = append(chunks, chunk)

		if end == len(content) {
			break
		}
	}

	return chunks
}

func (s *RAGService) generateSimpleEmbedding(text string) []float64 {
	dim := 100
	embedding := make([]float64, dim)

	tokens := tokenizeForEmbedding(text)
	for _, token := range tokens {
		hash := 0
		for _, c := range token {
			hash = (hash*31 + int(c)) % dim
		}
		embedding[hash] += 1.0
	}

	norm := 0.0
	for _, v := range embedding {
		norm += v * v
	}
	norm = math.Sqrt(norm)

	if norm > 0 {
		for i := range embedding {
			embedding[i] /= norm
		}
	}

	return embedding
}

// calculateSimilarity 保留为兼容入口，相似度统一走本包唯一的 Cosine 实现。
func (s *RAGService) calculateSimilarity(text1, text2 string) float64 {
	return Cosine(s.generateSimpleEmbedding(text1), s.generateSimpleEmbedding(text2))
}

func (s *RAGService) deleteChunksByDoc(kbID, docID string) {
	chunks := s.chunks[kbID]
	var newChunks []model.DocumentChunk
	for _, chunk := range chunks {
		if chunk.DocumentID != docID {
			newChunks = append(newChunks, chunk)
		}
	}
	s.chunks[kbID] = newChunks

	if kb, exists := s.knowledgeBases[kbID]; exists {
		kb.DocCount--
		kb.ChunkCount = len(newChunks)
	}
}

func tokenizeForEmbedding(text string) []string {
	var tokens []string
	current := strings.Builder{}
	for _, c := range text {
		if c >= 0x4E00 && c <= 0x9FFF {
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
			tokens = append(tokens, string(c))
		} else if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
		} else {
			current.WriteRune(c)
		}
	}
	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}
	return tokens
}

// findDocument 通过 docIndex 做 O(1) 查找，替代遍历所有知识库的线性扫描。
func (s *RAGService) findDocument(docID string) (model.Document, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	doc, exists := s.docIndex[docID]
	return doc, exists
}

func (s *RAGService) ContextForQuery(query string, kbID string) string {
	response := s.Search(query, kbID, 3)

	if len(response.Results) == 0 {
		return ""
	}

	var context strings.Builder
	context.WriteString("相关知识：\n")
	for _, result := range response.Results {
		context.WriteString("- ")
		context.WriteString(result.DocTitle)
		context.WriteString(": ")
		context.WriteString(result.Chunk.Content)
		context.WriteString("\n")
	}

	return context.String()
}
