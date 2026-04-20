package main

import (
	"context"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"

	"ai-customer-service/chat"
	"ai-customer-service/config"
	"ai-customer-service/handler"
	"ai-customer-service/rag"
)

func main() {
	// 加载配置
	cfg := config.Load()

	if cfg.OpenAIKey == "" {
		log.Fatal("请设置 OPENAI_API_KEY 环境变量或在 .env 文件中配置")
	}

	// 初始化 RAG 引擎
	loader := rag.NewDocumentLoader(cfg.KnowledgeDir)
	splitter := rag.NewTextSplitter(cfg.ChunkSize, cfg.ChunkOverlap)
	ragEngine := rag.NewEngine(loader, splitter, nil) // vectorStore 在 Initialize 时按需创建

	// 尝试初始化知识库
	if err := ragEngine.Initialize(context.Background()); err != nil {
		log.Printf("⚠️ 知识库初始化失败（RAG 功能不可用）: %v", err)
	}

	// 初始化聊天服务（内部创建 OpenAI 客户端）
	chatService := chat.NewService(ragEngine)

	// 初始化路由
	r := gin.Default()

	// 注册路由
	h := handler.NewHandler(chatService, ragEngine)
	h.RegisterRoutes(r)

	// 启动服务
	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("🤖 AI 智能客服服务已启动，访问 http://localhost%s", addr)
	if err := r.Run(addr); err != nil {
		chatService.Close()
		log.Fatalf("服务启动失败: %v", err)
	}
}
