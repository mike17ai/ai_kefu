package rag

import (
	"context"
	"fmt"
	"log"
	"strings"

	openai "github.com/sashabaranov/go-openai"
	"ai-customer-service/config"
)

// Engine RAG 引擎，组合文档加载、分块、向量存储
type Engine struct {
	loader      *DocumentLoader
	splitter    *TextSplitter
	vectorStore *VectorStore
	initialized bool
	client      *openai.Client
}

func NewEngine(loader *DocumentLoader, splitter *TextSplitter, vectorStore *VectorStore) *Engine {
	cfg := config.AppConfig

	// 创建 OpenAI 客户端用于 embedding
	clientConfig := openai.DefaultConfig(cfg.OpenAIKey)
	if cfg.OpenAIBaseURL != "" {
		clientConfig.BaseURL = cfg.OpenAIBaseURL
	}
	client := openai.NewClientWithConfig(clientConfig)

	return &Engine{
		loader:      loader,
		splitter:    splitter,
		vectorStore: vectorStore,
		client:      client,
	}
}

// Initialize 加载知识库并构建向量索引
func (e *Engine) Initialize(ctx context.Context) error {
	if e.initialized {
		return nil
	}

	// 如果没有外部注入 VectorStore，则创建一个
	if e.vectorStore == nil {
		cfg := config.AppConfig
		embeddingProvider := NewOpenAIEmbeddingProvider(e.client, cfg.EmbeddingModel)
		e.vectorStore = NewVectorStore(embeddingProvider)
	}

	// 1. 加载文档
	docs, err := e.loader.LoadAll()
	if err != nil {
		return fmt.Errorf("加载文档失败: %w", err)
	}

	if len(docs) == 0 {
		log.Println("⚠️ 知识库为空，RAG 功能将不可用")
		e.initialized = true
		return nil
	}

	log.Printf("📚 加载了 %d 个文档", len(docs))

	// 2. 文本分块
	chunks := e.splitter.ChunkAll(docs)
	log.Printf("✂️ 分割为 %d 个文本块", len(chunks))

	// 3. 生成向量并存储
	if err := e.vectorStore.AddChunks(ctx, chunks); err != nil {
		return fmt.Errorf("生成向量嵌入失败: %w", err)
	}

	log.Printf("🔍 向量索引构建完成，共 %d 个向量", e.vectorStore.ChunkCount())
	e.initialized = true
	return nil
}

// Query 检索相关文档
func (e *Engine) Query(ctx context.Context, query string, topK int) ([]SearchResult, error) {
	if !e.initialized {
		return nil, fmt.Errorf("RAG 引擎未初始化")
	}

	if e.vectorStore == nil || e.vectorStore.ChunkCount() == 0 {
		return nil, nil
	}

	return e.vectorStore.Search(ctx, query, topK)
}

// BuildContext 构建 RAG 上下文提示
func (e *Engine) BuildContext(ctx context.Context, query string) (string, error) {
	cfg := config.AppConfig
	topK := cfg.RAGTopK
	if topK <= 0 {
		topK = 3
	}

	results, err := e.Query(ctx, query, topK)
	if err != nil || len(results) == 0 {
		return "", err
	}

	var sb strings.Builder
	sb.WriteString("以下是从知识库中检索到的相关信息，请参考这些信息回答用户的问题：\n\n")

	for i, r := range results {
		sb.WriteString(fmt.Sprintf("【参考资料 %d】(来源: %s, 相关度: %.2f)\n%s\n", i+1, r.Chunk.Source, r.Score, r.Chunk.Content))
		if i < len(results)-1 {
			sb.WriteString("\n")
		}
	}

	sb.WriteString("\n请基于以上参考资料回答用户的问题。如果参考资料中没有相关信息，请根据你的知识回答，但要说明这不是来自知识库的信息。")

	return sb.String(), nil
}

// IsInitialized 检查是否已初始化
func (e *Engine) IsInitialized() bool {
	return e.initialized
}

// ChunkCount 返回向量存储的块数
func (e *Engine) ChunkCount() int {
	if e.vectorStore == nil {
		return 0
	}
	return e.vectorStore.ChunkCount()
}
