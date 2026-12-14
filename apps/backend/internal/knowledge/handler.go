package knowledge

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"interview-demo/backend/internal/model"
)

type Handler struct {
	ragService       *RAGService
	chunkerManager   *ChunkerManager
	embeddingService *EmbeddingService
	vectorDB         *VectorDatabase
}

func NewHandler(
	ragService *RAGService,
	chunkerManager *ChunkerManager,
	embeddingService *EmbeddingService,
	vectorDB *VectorDatabase,
) *Handler {
	return &Handler{
		ragService:       ragService,
		chunkerManager:   chunkerManager,
		embeddingService: embeddingService,
		vectorDB:         vectorDB,
	}
}

// embedAndStoreChunks 把 RAGService.AddDocument 已经生成好的分块写入向量库，
// 不再二次分块，因此 chunk ID / DocumentID 与 RAG 侧保持一致。
// 返回成功写入和失败的数量，失败以结构化日志记录并由调用方计入响应。
func (h *Handler) embedAndStoreChunks(kbID, docTitle string, chunks []model.DocumentChunk) (written, failed int) {
	for i := range chunks {
		chunk := chunks[i]
		result, err := h.embeddingService.EmbedText(chunk.Content)
		if err != nil {
			log.Printf("生成嵌入失败 [%s/%s]: %v", docTitle, chunk.ID, err)
			failed++
			continue
		}
		if err := h.vectorDB.InsertVector(kbID, result.Vector, chunk.Metadata, &chunk); err != nil {
			log.Printf("存储向量失败 [%s/%s]: %v", docTitle, chunk.ID, err)
			failed++
			continue
		}
		written++
	}
	return written, failed
}

// CreateKnowledgeBase  godoc
// @Summary     创建知识库
// @Description 创建新的知识库，同时创建对应的向量集合
// @Tags        知识库
// @Accept      json
// @Produce     json
// @Param       body body     object{name=string,description=string} true "创建请求"
// @Success     201  {object} map[string]interface{}
// @Failure     400  {object} map[string]interface{}
// @Failure     500  {object} map[string]interface{}
// @Router      /knowledge-base [post]
func (h *Handler) CreateKnowledgeBase(c *gin.Context) {
	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	kb := h.ragService.CreateKnowledgeBase(req.Name, req.Description)

	_, err := h.vectorDB.CreateCollectionWithID(kb.ID, req.Name, 1536)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("创建向量集合失败: %v", err)})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":           kb.ID,
		"name":         kb.Name,
		"description":  kb.Description,
		"collectionId": kb.ID,
		"createdAt":    kb.CreatedAt,
	})
}

// ListKnowledgeBases  godoc
// @Summary     列出知识库
// @Description 返回所有知识库列表（含文档数、分块数）
// @Tags        知识库
// @Produce     json
// @Success     200 {object} map[string]interface{}
// @Router      /knowledge-base [get]
func (h *Handler) ListKnowledgeBases(c *gin.Context) {
	kbs := h.ragService.ListKnowledgeBases()

	var result []gin.H
	for _, kb := range kbs {
		result = append(result, gin.H{
			"id":          kb.ID,
			"name":        kb.Name,
			"description": kb.Description,
			"docCount":    kb.DocCount,
			"chunkCount":  kb.ChunkCount,
			"createdAt":   kb.CreatedAt,
			"updatedAt":   kb.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"knowledgeBases": result,
		"count":          len(result),
	})
}

// GetKnowledgeBase  godoc
// @Summary     获取知识库详情
// @Description 获取指定知识库的详细信息，包含文档列表
// @Tags        知识库
// @Produce     json
// @Param       id path string true "知识库 ID"
// @Success     200 {object} map[string]interface{}
// @Failure     404 {object} map[string]interface{}
// @Router      /knowledge-base/{id} [get]
func (h *Handler) KnowledgeBaseDetail(c *gin.Context) {
	id := c.Param("id")

	kb, exists := h.ragService.KnowledgeBase(id)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "知识库不存在"})
		return
	}

	docs := h.ragService.Documents(id)

	c.JSON(http.StatusOK, gin.H{
		"id":          kb.ID,
		"name":        kb.Name,
		"description": kb.Description,
		"docCount":    kb.DocCount,
		"chunkCount":  kb.ChunkCount,
		"documents":   docs,
		"createdAt":   kb.CreatedAt,
		"updatedAt":   kb.UpdatedAt,
	})
}

// DeleteKnowledgeBase  godoc
// @Summary     删除知识库
// @Description 删除指定知识库及其向量集合
// @Tags        知识库
// @Produce     json
// @Param       id path string true "知识库 ID"
// @Success     200 {object} map[string]interface{}
// @Failure     404 {object} map[string]interface{}
// @Router      /knowledge-base/{id} [delete]
func (h *Handler) DeleteKnowledgeBase(c *gin.Context) {
	id := c.Param("id")

	if !h.ragService.DeleteKnowledgeBase(id) {
		c.JSON(http.StatusNotFound, gin.H{"error": "知识库不存在"})
		return
	}

	h.vectorDB.DeleteCollection(id)

	c.JSON(http.StatusOK, gin.H{"message": "知识库已删除"})
}

// AddDocument  godoc
// @Summary     添加文档
// @Description 向知识库中添加文档，自动进行分块和向量化存储
// @Tags        知识库
// @Accept      json
// @Produce     json
// @Param       id   path string                          true "知识库 ID"
// @Param       body body  object{title=string,content=string,source=string,mimeType=string} true "文档内容"
// @Success     201  {object} map[string]interface{}
// @Failure     400  {object} map[string]interface{}
// @Failure     404  {object} map[string]interface{}
// @Router      /knowledge-base/{id}/document [post]
func (h *Handler) AddDocument(c *gin.Context) {
	kbID := c.Param("id")

	var req struct {
		Title    string `json:"title" binding:"required"`
		Content  string `json:"content" binding:"required"`
		Source   string `json:"source"`
		MimeType string `json:"mimeType"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	if _, exists := h.ragService.KnowledgeBase(kbID); !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "知识库不存在"})
		return
	}

	doc := model.Document{
		ID:      uuid.New().String(),
		Title:   req.Title,
		Content: req.Content,
		Source:  req.Source,
		Metadata: map[string]interface{}{
			"mime_type": req.MimeType,
		},
	}

	// AddDocument 内部已完成分块；这里直接取回同一批 chunk，避免二次分块并复用 chunk ID
	addedDoc := h.ragService.AddDocument(kbID, doc)
	chunks := h.ragService.DocumentChunks(kbID, addedDoc.ID)
	log.Printf("文档 %s 分块完成: %d 个块", addedDoc.ID, len(chunks))

	written, failed := h.embedAndStoreChunks(kbID, addedDoc.Title, chunks)

	status := http.StatusCreated
	resp := gin.H{
		"document":      addedDoc,
		"chunks":        len(chunks),
		"chunksWritten": written,
		"chunksFailed":  failed,
		"success":       failed == 0,
		"partial":       failed > 0 && written > 0,
	}
	switch {
	case failed > 0 && written > 0:
		resp["message"] = fmt.Sprintf("文档已添加，%d/%d 个分块向量化失败", failed, len(chunks))
	case failed > 0:
		status = http.StatusInternalServerError
		resp["message"] = fmt.Sprintf("文档已保存，但全部 %d 个分块向量化失败", len(chunks))
	default:
		resp["message"] = "文档添加成功"
	}
	c.JSON(status, resp)
}

// GetDocuments  godoc
// @Summary     获取文档列表
// @Description 获取指定知识库的文档列表
// @Tags        知识库
// @Produce     json
// @Param       id path string true "知识库 ID"
// @Success     200 {object} map[string]interface{}
// @Router      /knowledge-base/{id}/document [get]
func (h *Handler) KnowledgeBaseDocuments(c *gin.Context) {
	kbID := c.Param("id")

	docs := h.ragService.Documents(kbID)

	c.JSON(http.StatusOK, gin.H{
		"documents": docs,
		"count":     len(docs),
	})
}

// GetDocumentChunks  godoc
// @Summary     获取文档分块
// @Description 获取指定文档的分块列表（含分块内容、索引、元数据）
// @Tags        知识库
// @Produce     json
// @Param       id    path string true "知识库 ID"
// @Param       docId path string true "文档 ID"
// @Success     200 {object} map[string]interface{}
// @Failure     404 {object} map[string]interface{}
// @Router      /knowledge-base/{id}/document/{docId}/chunks [get]
func (h *Handler) DocumentChunks(c *gin.Context) {
	kbID := c.Param("id")
	docID := c.Param("docId")

	if _, exists := h.ragService.KnowledgeBase(kbID); !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "知识库不存在"})
		return
	}

	chunks := h.ragService.DocumentChunks(kbID, docID)

	// 清除 embedding 向量，避免传输大量浮点数据
	result := make([]gin.H, 0, len(chunks))
	for _, chunk := range chunks {
		result = append(result, gin.H{
			"id":          chunk.ID,
			"document_id": chunk.DocumentID,
			"content":     chunk.Content,
			"chunk_index": chunk.ChunkIndex,
			"metadata":    chunk.Metadata,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"chunks": result,
		"count":  len(result),
	})
}

// DeleteDocument  godoc
// @Summary     删除文档
// @Description 从知识库中删除指定文档
// @Tags        知识库
// @Produce     json
// @Param       id    path string true "知识库 ID"
// @Param       docId path string true "文档 ID"
// @Success     200 {object} map[string]interface{}
// @Failure     404 {object} map[string]interface{}
// @Router      /knowledge-base/{id}/document/{docId} [delete]
func (h *Handler) DeleteDocument(c *gin.Context) {
	kbID := c.Param("id")
	docID := c.Param("docId")

	if !h.ragService.DeleteDocument(kbID, docID) {
		c.JSON(http.StatusNotFound, gin.H{"error": "文档不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "文档已删除"})
}

// BatchAddDocuments  godoc
// @Summary     批量添加文档
// @Description 向知识库中批量添加多篇文档，每篇自动分块和向量化
// @Tags        知识库
// @Accept      json
// @Produce     json
// @Param       id   path string                            true "知识库 ID"
// @Param       body body  object{documents=[]object{title=string,content=string}} true "批量文档"
// @Success     201  {object} map[string]interface{}
// @Failure     400  {object} map[string]interface{}
// @Failure     404  {object} map[string]interface{}
// @Router      /knowledge-base/{id}/documents/batch [post]
func (h *Handler) BatchAddDocuments(c *gin.Context) {
	kbID := c.Param("id")

	var req struct {
		Documents []struct {
			Title    string `json:"title" binding:"required"`
			Content  string `json:"content" binding:"required"`
			Source   string `json:"source"`
			MimeType string `json:"mimeType"`
		} `json:"documents" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	if _, exists := h.ragService.KnowledgeBase(kbID); !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "知识库不存在"})
		return
	}

	var results []gin.H
	var addedCount, failedCount int

	for _, docReq := range req.Documents {
		doc := model.Document{
			ID:      uuid.New().String(),
			Title:   docReq.Title,
			Content: docReq.Content,
			Source:  docReq.Source,
			Metadata: map[string]interface{}{
				"mime_type": docReq.MimeType,
			},
		}

		// 与单篇添加一致：复用 AddDocument 已生成的分块，只分块一次
		addedDoc := h.ragService.AddDocument(kbID, doc)
		chunks := h.ragService.DocumentChunks(kbID, addedDoc.ID)
		written, failed := h.embedAndStoreChunks(kbID, addedDoc.Title, chunks)

		if failed > 0 {
			failedCount++
		} else {
			addedCount++
		}
		results = append(results, gin.H{
			"id":            addedDoc.ID,
			"title":         addedDoc.Title,
			"chunks":        len(chunks),
			"chunksWritten": written,
			"chunksFailed":  failed,
			"partial":       failed > 0 && written > 0,
			"success":       failed == 0,
		})
	}

	status := http.StatusCreated
	message := fmt.Sprintf("成功添加 %d 篇文档", addedCount)
	if failedCount > 0 {
		message = fmt.Sprintf("添加 %d 篇文档，其中 %d 篇存在向量化失败", addedCount, failedCount)
		if addedCount == 0 {
			status = http.StatusInternalServerError
		}
	}

	c.JSON(status, gin.H{
		"total":   len(req.Documents),
		"added":   addedCount,
		"failed":  failedCount,
		"partial": failedCount > 0,
		"results": results,
		"message": message,
	})
}

// Search  godoc
// @Summary     搜索知识库
// @Description 在知识库中搜索相关文档（支持语义搜索 / 混合搜索）
// @Tags        知识库
// @Accept      json
// @Produce     json
// @Param       body body     object{query=string,knowledgeBaseId=string,topK=int,hybrid=bool} true "搜索请求"
// @Success     200  {object} map[string]interface{}
// @Failure     400  {object} map[string]interface{}
// @Router      /knowledge-base/search [post]
func (h *Handler) Search(c *gin.Context) {
	var req struct {
		Query           string `json:"query" binding:"required"`
		KnowledgeBaseID string `json:"knowledgeBaseId"`
		TopK            int    `json:"topK"`
		Hybrid          bool   `json:"hybrid"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	if req.TopK <= 0 {
		req.TopK = 5
	}

	var response model.SearchResponse
	if req.Hybrid {
		response = h.ragService.HybridSearch(req.Query, req.KnowledgeBaseID, req.TopK, true)
	} else {
		response = h.ragService.Search(req.Query, req.KnowledgeBaseID, req.TopK)
	}

	c.JSON(http.StatusOK, gin.H{
		"query":   req.Query,
		"results": response.Results,
		"count":   len(response.Results),
	})
}

// GetConfig  godoc
// @Summary     获取知识库配置
// @Description 返回当前分块策略和向量化配置
// @Tags        知识库
// @Produce     json
// @Success     200 {object} map[string]interface{}
// @Router      /knowledge-base/config [get]
func (h *Handler) GetConfig(c *gin.Context) {
	strategy, chunkSize, overlap := h.chunkerManager.GetConfig()

	c.JSON(http.StatusOK, gin.H{
		"chunkStrategy":  strategy,
		"chunkSize":      chunkSize,
		"overlap":        overlap,
		"embeddingModel": string(h.embeddingService.GetModel()),
		"dimensions":     h.embeddingService.Dimensions(),
	})
}

// UpdateConfig  godoc
// @Summary     更新知识库配置
// @Description 动态更新分块策略（fixed/recursive/token/markdown）和向量化模型（openai/bge/local）
// @Tags        知识库
// @Accept      json
// @Produce     json
// @Param       body body     object{chunkStrategy=string,chunkSize=int,overlap=int,embeddingModel=string} true "配置"
// @Success     200 {object} map[string]interface{}
// @Failure     400 {object} map[string]interface{}
// @Router      /knowledge-base/config [put]
func (h *Handler) UpdateConfig(c *gin.Context) {
	var req struct {
		ChunkStrategy  string `json:"chunkStrategy"`
		ChunkSize      int    `json:"chunkSize"`
		Overlap        int    `json:"overlap"`
		EmbeddingModel string `json:"embeddingModel"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	if req.ChunkStrategy != "" {
		h.chunkerManager.UpdateConfig(ChunkingStrategy(req.ChunkStrategy), req.ChunkSize, req.Overlap)
	}

	if req.EmbeddingModel != "" {
		h.embeddingService.UpdateModel(EmbeddingModel(req.EmbeddingModel))
	}

	strategy, chunkSize, overlap := h.chunkerManager.GetConfig()

	c.JSON(http.StatusOK, gin.H{
		"chunkStrategy":  strategy,
		"chunkSize":      chunkSize,
		"overlap":        overlap,
		"embeddingModel": string(h.embeddingService.GetModel()),
		"dimensions":     h.embeddingService.Dimensions(),
		"message":        "配置已更新",
	})
}
