package knowledge

import (
	"encoding/json"
	"errors"
	"math"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"interview-demo/backend/internal/model"
)

var ErrCollectionNotFound = errors.New("collection not found")

type EmbeddingModel string

const (
	EmbeddingOpenAI EmbeddingModel = "openai"
	EmbeddingBGE    EmbeddingModel = "bge"
	EmbeddingLocal  EmbeddingModel = "local"
)

type EmbeddingService struct {
	model      EmbeddingModel
	dimensions int
	mu         sync.RWMutex
	// failOn 用于离线/demo 场景下模拟部分嵌入失败，便于测试错误上报；正常为 nil。
	failOn func(text string) bool
}

func NewEmbeddingService(model EmbeddingModel) *EmbeddingService {
	dimensions := 1536
	switch model {
	case EmbeddingBGE:
		dimensions = 1024
	case EmbeddingLocal:
		dimensions = 768
	}
	return &EmbeddingService{
		model:      model,
		dimensions: dimensions,
	}
}

type EmbeddingResult struct {
	Vector     []float64
	TokenCount int
}

// UpdateModel 动态切换 Embedding 模型，同时更新向量维度
func (s *EmbeddingService) UpdateModel(model EmbeddingModel) {
	s.mu.Lock()
	defer s.mu.Unlock()

	dimensions := 1536
	switch model {
	case EmbeddingBGE:
		dimensions = 1024
	case EmbeddingLocal:
		dimensions = 768
	}
	s.model = model
	s.dimensions = dimensions
}

// GetModel 返回当前使用的 Embedding 模型名称
func (s *EmbeddingService) GetModel() EmbeddingModel {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.model
}

// Dimensions 返回当前向量维度
func (s *EmbeddingService) Dimensions() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.dimensions
}

// EmbedText 返回文本的向量表示。
//
// 注意：当前是【离线 / demo 实现】，generateMockEmbedding 使用确定性哈希生成伪向量，
// 并不调用真实在线 Embedding 模型；接口保持不变，接入真实模型时只需替换内部实现。
func (s *EmbeddingService) EmbedText(text string) (*EmbeddingResult, error) {
	s.mu.RLock()
	failOn := s.failOn
	s.mu.RUnlock()
	if failOn != nil && failOn(text) {
		return nil, errors.New("模拟嵌入失败")
	}

	vector := s.generateMockEmbedding(text)
	return &EmbeddingResult{
		Vector:     vector,
		TokenCount: len([]rune(text)) / 4,
	}, nil
}

func (s *EmbeddingService) EmbedBatch(texts []string) ([]*EmbeddingResult, error) {
	var results []*EmbeddingResult
	for _, text := range texts {
		result, err := s.EmbedText(text)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}
	return results, nil
}

// generateMockEmbedding 是【离线 / demo 用】的哈希 embedding：
// 把字符散列到维度槽位并做 L2 归一化，仅用于无外部模型时的演示与测试。
// 生产环境应替换为真实的 Embedding 模型调用，但对外接口保持不变。
func (s *EmbeddingService) generateMockEmbedding(text string) []float64 {
	vector := make([]float64, s.dimensions)

	hash := 0
	for _, c := range text {
		hash = (hash*31 + int(c)) % s.dimensions
		vector[hash] += 1.0
	}

	for i := range vector {
		vector[i] += math.Sin(float64(i)*0.1) * 0.01
	}

	norm := 0.0
	for _, v := range vector {
		norm += v * v
	}
	norm = math.Sqrt(norm)
	if norm > 0 {
		for i := range vector {
			vector[i] /= norm
		}
	}

	return vector
}

type VectorDatabase struct {
	collections map[string]*Collection
	mu          sync.RWMutex
}

type Collection struct {
	ID        string
	Name      string
	Dimension int
	Vectors   []VectorEntry
	CreatedAt time.Time
}

type VectorEntry struct {
	ID       string
	Vector   []float64
	Metadata map[string]interface{}
	Document *model.DocumentChunk
}

func NewVectorDatabase() *VectorDatabase {
	return &VectorDatabase{
		collections: make(map[string]*Collection),
	}
}

func (db *VectorDatabase) CreateCollection(name string, dimension int) (*Collection, error) {
	return db.CreateCollectionWithID(uuid.New().String(), name, dimension)
}

func (db *VectorDatabase) CreateCollectionWithID(id, name string, dimension int) (*Collection, error) {
	db.mu.Lock()
	defer db.mu.Unlock()

	collection := &Collection{
		ID:        id,
		Name:      name,
		Dimension: dimension,
		Vectors:   make([]VectorEntry, 0),
		CreatedAt: time.Now(),
	}

	db.collections[collection.ID] = collection
	return collection, nil
}

func (db *VectorDatabase) DeleteCollection(id string) bool {
	db.mu.Lock()
	defer db.mu.Unlock()

	_, exists := db.collections[id]
	if !exists {
		return false
	}
	delete(db.collections, id)
	return true
}

func (db *VectorDatabase) Collection(id string) (*Collection, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	collection, exists := db.collections[id]
	return collection, exists
}

func (db *VectorDatabase) InsertVector(collectionID string, vector []float64, metadata map[string]interface{}, chunk *model.DocumentChunk) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	collection, exists := db.collections[collectionID]
	if !exists {
		return ErrCollectionNotFound
	}

	entry := VectorEntry{
		ID:       uuid.New().String(),
		Vector:   vector,
		Metadata: metadata,
		Document: chunk,
	}

	collection.Vectors = append(collection.Vectors, entry)
	return nil
}

func (db *VectorDatabase) SearchVector(collectionID string, queryVector []float64, topK int) ([]SearchResultItem, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	collection, exists := db.collections[collectionID]
	if !exists {
		return nil, ErrCollectionNotFound
	}

	if topK <= 0 {
		topK = 5
	}

	type scoredVecItem struct {
		entry VectorEntry
		score float64
	}

	var scored []scoredVecItem
	for _, entry := range collection.Vectors {
		score := Cosine(queryVector, entry.Vector)
		scored = append(scored, scoredVecItem{entry: entry, score: score})
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})

	if topK > len(scored) {
		topK = len(scored)
	}

	var results []SearchResultItem
	for i := 0; i < topK; i++ {
		results = append(results, SearchResultItem{
			ID:       scored[i].entry.ID,
			Score:    scored[i].score,
			Metadata: scored[i].entry.Metadata,
			Chunk:    scored[i].entry.Document,
		})
	}

	return results, nil
}

type SearchResultItem struct {
	ID       string
	Score    float64
	Metadata map[string]interface{}
	Chunk    *model.DocumentChunk
}

// Cosine 是本包唯一的余弦相似度实现，向量检索与 RAG 相似度计算统一调用它。
func Cosine(a, b []float64) float64 {
	if len(a) != len(b) {
		return 0
	}

	dotProduct := 0.0
	normA := 0.0
	normB := 0.0

	for i := range a {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	normA = math.Sqrt(normA)
	normB = math.Sqrt(normB)

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (normA * normB)
}

// cosineSimilarity 保留为包内兼容别名，实际实现统一收敛到 Cosine。
func cosineSimilarity(a, b []float64) float64 {
	return Cosine(a, b)
}

func (db *VectorDatabase) ExportCollection(id string) ([]byte, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	collection, exists := db.collections[id]
	if !exists {
		return nil, ErrCollectionNotFound
	}

	return json.Marshal(collection)
}

func (db *VectorDatabase) ImportCollection(data []byte) error {
	var collection Collection
	if err := json.Unmarshal(data, &collection); err != nil {
		return err
	}

	db.mu.Lock()
	defer db.mu.Unlock()

	db.collections[collection.ID] = &collection
	return nil
}
