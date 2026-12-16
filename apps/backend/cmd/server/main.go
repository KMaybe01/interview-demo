// @title           Interview Demo API
// @version         1.0
// @description     AI Agent Demo — Go + Gin 后端，提供 13 个技术演示场景的 API 支持
// @host            localhost:8080
// @BasePath        /api
// @schemes         http

// @contact.name   Developer
// @contact.email  dev@example.com

// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
// @description 输入格式: "Bearer {token}"

package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"interview-demo/backend/internal/agent"
	"interview-demo/backend/internal/alert"
	"interview-demo/backend/internal/auth"
	"interview-demo/backend/internal/chat"
	"interview-demo/backend/internal/encryptedlog"
	"interview-demo/backend/internal/gis"
	"interview-demo/backend/internal/health"
	"interview-demo/backend/internal/knowledge"
	"interview-demo/backend/internal/lrucache"
	"interview-demo/backend/internal/memory"
	"interview-demo/backend/internal/middleware"
	"interview-demo/backend/internal/payment"
	"interview-demo/backend/internal/rbac"
	"interview-demo/backend/internal/requestload"
	"interview-demo/backend/internal/schema"
	"interview-demo/backend/internal/sse"
	"interview-demo/backend/internal/upload"
	"interview-demo/backend/internal/vitals"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/swaggo/files"
	"github.com/swaggo/gin-swagger"
	_ "interview-demo/backend/docs"
)

// initDocsHandler godoc
// @Summary     初始化文档
// @Description 从本地目录加载文档到知识库（含分块和向量化）
// @Tags        知识库
// @Produce     json
// @Success     200 {object} map[string]interface{}
// @Failure     500 {object} map[string]interface{}
// @Router      /knowledge-base/init-docs [post]
func initDocsHandler(loader *knowledge.DocLoader, docsDir string) gin.HandlerFunc {
	return func(c *gin.Context) {
		results, err := loader.LoadDocsFromDir(docsDir)
		if err != nil {
			log.Printf("init-docs: load docs from %q failed: %v", docsDir, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "加载文档失败"})
			return
		}
		totalDocs, totalChunks := 0, 0
		for _, r := range results {
			totalDocs += r.DocCount
			totalChunks += r.ChunkCount
		}
		c.JSON(http.StatusOK, gin.H{
			"knowledgeBases": results,
			"totalKBs":       len(results),
			"totalDocs":      totalDocs,
			"totalChunks":    totalChunks,
			"message":        fmt.Sprintf("loaded %d knowledge bases, %d docs, %d chunks", len(results), totalDocs, totalChunks),
		})
	}
}

func main() {
	// 加载 .env 文件（优先当前目录 apps/backend/，其次仓库根目录）
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../../.env")

	// 默认以 release 模式启动；只有显式设置为 debug/test 才切换。
	switch strings.ToLower(os.Getenv("GIN_MODE")) {
	case gin.DebugMode:
		gin.SetMode(gin.DebugMode)
	case gin.TestMode:
		gin.SetMode(gin.TestMode)
	default:
		gin.SetMode(gin.ReleaseMode)
	}

	// CORS 与 WS 的 Origin 必须在 .env 加载后、注册路由前配置，
	// 未配置时默认不放行任意站点 / 跨站 WebSocket。
	middleware.ConfigureCORS(os.Getenv("CORS_ORIGIN"))
	alert.ConfigureAlertWS(os.Getenv("CORS_ORIGIN"))

	// 根 ctx 同时驱动优雅退出与后台 ticker 的停止。
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	r := gin.Default()
	r.MaxMultipartMemory = 100 << 20
	r.Use(middleware.CORS())

	// Swagger 仅在非 release 环境（或显式开启）注册。
	if gin.Mode() != gin.ReleaseMode || strings.EqualFold(os.Getenv("ENABLE_SWAGGER"), "true") {
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Println("Warning: OPENAI_API_KEY not set")
	}

	authService := auth.NewService()
	llmService := chat.NewLLMService(apiKey)
	geminiApiKey := os.Getenv("GEMINI_API_KEY")
	geminiLLMService := chat.NewGeminiLLMService(geminiApiKey)
	agnesApiKey := os.Getenv("AGNES_API_KEY")
	agnesLLMService := chat.NewAgnesLLMService(agnesApiKey)
	memoryService := memory.NewService()
	ragService := knowledge.NewRAGService()
	chunkerManager := knowledge.NewChunkerManager()
	embeddingService := knowledge.NewEmbeddingService(knowledge.EmbeddingOpenAI)
	vectorDB := knowledge.NewVectorDatabase()
	modelManager := chat.DefaultModelManager()
	agentFactory := agent.NewFactory(llmService, ragService)
	agentHandler := agent.NewHandler(agentFactory, modelManager)
	chatHandler := chat.NewHandler(
		llmService, memoryService, ragService,
		func(id string) chat.AgentExecutor {
			agt, ok := agentHandler.Agent(id)
			if !ok {
				return nil
			}
			return agt
		},
		func(agentType, name string) chat.AgentExecutor {
			var t agent.Type
			switch agentType {
			case "react":
				t = agent.TypeReAct
			case "function":
				t = agent.TypeFunction
			case "multi":
				t = agent.TypeMulti
			default:
				t = agent.TypeReAct
			}
			return agentFactory.CreateAgent(t, name)
		},
	)
	chatHandler.SetGeminiLLMService(geminiLLMService)
	chatHandler.SetAgnesLLMService(agnesLLMService)
	knowledgeHandler := knowledge.NewHandler(ragService, chunkerManager, embeddingService, vectorDB)
	modelHandler := chat.NewModelHandler(modelManager)

	docsDir := os.Getenv("DOCS_DIR")
	if docsDir == "" {
		docsDir = "../../docs"
	}
	docLoader := knowledge.NewDocLoader(ragService, chunkerManager, embeddingService, vectorDB)

	// 公开端点：仅登录/刷新/验签/健康检查（well-known 由 setupAI 注册在
	// /.well-known/agent.json，本来就不在 /api 前缀下，保持公开）。
	public := r.Group("/api")
	public.Use(middleware.ResponseCacher())
	{
		public.POST("/auth/login", authService.Login)
		public.POST("/auth/refresh", authService.RefreshToken)
		public.GET("/auth/check", authService.CheckToken)
		public.GET("/health", health.HealthCheck)
	}

	// 其余所有 /api 端点默认要求 Bearer Token；不再使用嵌套子组挂中间件，
	// 避免新增路由时遗漏鉴权。
	protected := r.Group("/api")
	protected.Use(authService.AuthMiddleware(), middleware.ResponseCacher())
	{
		protected.GET("/auth/used-tokens", authService.UsedTokenCount)

		protected.GET("/sse/logs", sse.SSELogStream)
		protected.GET("/sse/encrypted-logs", encryptedlog.EncryptedLogStream)
		protected.GET("/upload/download/:uploadId", upload.DownloadUpload)
		protected.GET("/alerts", alert.AlertDispatcher)

		chatRoutes := protected.Group("")
		chatRoutes.Use(middleware.PromptGuard())
		{
			chatRoutes.POST("/chat", chatHandler.Chat)
			chatRoutes.POST("/chat/stream", chatHandler.ChatStream)
			chatRoutes.GET("/chat/history/:conversationId", chatHandler.History)
			chatRoutes.DELETE("/chat/history/:conversationId", chatHandler.ClearHistory)
		}

		protected.POST("/knowledge-base", knowledgeHandler.CreateKnowledgeBase)
		protected.GET("/knowledge-base", knowledgeHandler.ListKnowledgeBases)
		protected.GET("/knowledge-base/config", knowledgeHandler.GetConfig)
		protected.PUT("/knowledge-base/config", knowledgeHandler.UpdateConfig)
		protected.POST("/knowledge-base/search", knowledgeHandler.Search)
		protected.GET("/knowledge-base/:id", knowledgeHandler.KnowledgeBaseDetail)
		protected.DELETE("/knowledge-base/:id", knowledgeHandler.DeleteKnowledgeBase)
		protected.POST("/knowledge-base/:id/document", knowledgeHandler.AddDocument)
		protected.POST("/knowledge-base/:id/documents/batch", knowledgeHandler.BatchAddDocuments)
		protected.GET("/knowledge-base/:id/document", knowledgeHandler.KnowledgeBaseDocuments)
		protected.DELETE("/knowledge-base/:id/document/:docId", knowledgeHandler.DeleteDocument)
		protected.GET("/knowledge-base/:id/document/:docId/chunks", knowledgeHandler.DocumentChunks)
		protected.POST("/knowledge-base/init-docs", initDocsHandler(docLoader, docsDir))

		protected.GET("/models", modelHandler.ListModels)
		protected.GET("/models/:id", modelHandler.ModelDetail)
		protected.POST("/models/:id/chat", modelHandler.Chat)

		protected.GET("/agents", agentHandler.ListAgents)
		protected.POST("/agents", agentHandler.CreateAgent)
		protected.POST("/agents/:id/execute", agentHandler.ExecuteAgent)
		protected.POST("/agents/:id/stream", agentHandler.ExecuteAgentStream)
		protected.DELETE("/agents/:id", agentHandler.DeleteAgent)

		protected.GET("/mcp/tools", agent.ListMCPTools)

		protected.POST("/telemetry/report", vitals.ReportTelemetry)
		protected.GET("/telemetry/history", vitals.GetTelemetryHistory)
		protected.GET("/telemetry/summary", vitals.GetTelemetrySummary)

		protected.POST("/monitor/report", vitals.ReportMonitor)
		protected.GET("/monitor/history", vitals.GetMonitorHistory)
		protected.GET("/monitor/summary", vitals.GetMonitorSummary)
		protected.POST("/monitor/bundle/report", vitals.ReportBundle)
		protected.GET("/monitor/bundle/summary", vitals.GetBundleSummary)
		protected.GET("/monitor/bundle/history", vitals.GetBundleHistory)

		protected.GET("/gis/points", gis.GISPoints)
		protected.GET("/schema/config", schema.SchemaConfig)
		protected.POST("/schema/validate", schema.ValidateSchema)
		protected.POST("/upload/init", upload.InitUpload)
		protected.POST("/upload/chunk", upload.UploadChunk)
		protected.POST("/upload/complete", upload.CompleteUpload)
		protected.GET("/upload/status/:uploadId", upload.UploadStatus)
		protected.GET("/upload/sessions", upload.ListUploadSessions)
		protected.POST("/rbac/check", rbac.CheckPermissions)
		protected.GET("/services", lrucache.Services)
		protected.GET("/config", lrucache.Config)
		protected.GET("/logs", lrucache.Logs)
		protected.GET("/request-loading/demo", requestload.DemoRequest)
		protected.POST("/payments/create", payment.CreatePayment)
		protected.POST("/payments/process/:id", payment.ProcessPayment)
		protected.GET("/payments/order/:id", payment.OrderDetail)
		protected.GET("/payments/orders", payment.ListOrders)
		protected.POST("/payments/transition/:id", payment.TransitionPayment)
		protected.POST("/payments/idempotency-test", payment.IdempotencyTest)
		protected.POST("/payments/security-check", payment.SecurityCheck)
		protected.POST("/payments/retry-demo", payment.RetryDemo)

		protected.POST("/vitals/report", vitals.ReportVitals)
		protected.GET("/vitals/summary", vitals.VitalsSummaryReport)
		protected.GET("/vitals/history", vitals.VitalsHistory)
		protected.POST("/vitals/page-report", vitals.ReportPage)
		protected.GET("/vitals/pages", vitals.PageSummaryReport)
		protected.GET("/vitals/page-history", vitals.PageHistory)
	}

	r.GET("/healthz", func(c *gin.Context) {
		// Healthz godoc
		// @Summary     K8s 健康检查
		// @Description Kubernetes 存活探针
		// @Tags        监控
		// @Produce     json
		// @Success     200 {object} map[string]interface{}
		// @Router      /healthz [get]

		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	// 浏览器 WebSocket 无法携带自定义 Authorization 头，故 /ws/alerts 仍保持
	// 独立入口；跨站连接由 ConfigureAlertWS 的 CheckOrigin 精确拦截。
	r.GET("/ws/alerts", alert.AlertDispatcher)

	fmt.Println("=====================================")
	fmt.Printf("Loading docs from: %s\n", docsDir)
	results, err := docLoader.LoadDocsFromDir(docsDir)
	if err != nil {
		fmt.Printf("Doc loading failed: %v\n", err)
	} else {
		totalDocs, totalChunks := 0, 0
		for _, r := range results {
			totalDocs += r.DocCount
			totalChunks += r.ChunkCount
		}
		fmt.Printf("Docs loaded: %d knowledge bases, %d docs, %d chunks\n", len(results), totalDocs, totalChunks)
	}
	fmt.Println("=====================================")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// 统一 AI 能力入口：/api/ai/*（含 MCP 与 A2A），全部要求鉴权。
	setupAI(ctx, protected, r, ragService, port)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	go func() {
		log.Printf("Backend running on :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("listen error: %s\n", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	stop() // 通知后台 ticker（如 obs 清理）立即退出
	log.Println("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
