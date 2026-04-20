package rag

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"

	openai "github.com/sashabaranov/go-openai"
)

// Chunk 文本块
type Chunk struct {
	DocumentID string            `json:"document_id"`
	Index      int               `json:"index"`
	Content    string            `json:"content"`
	Embedding  []float64         `json:"embedding,omitempty"`
	Source     string            `json:"source"`
	Metadata   map[string]string `json:"metadata,omitempty"`
}

// SearchResult 检索结果
type SearchResult struct {
	Chunk    Chunk   `json:"chunk"`
	Score    float64 `json:"score"`
}

// EmbeddingProvider 向量嵌入提供者
type EmbeddingProvider interface {
	Embed(ctx context.Context, texts []string) ([][]float64, error)
}

// OpenAIEmbeddingProvider 基于 OpenAI 的向量嵌入
type OpenAIEmbeddingProvider struct {
	client *openai.Client
	model  string
}

func NewOpenAIEmbeddingProvider(client *openai.Client, model string) *OpenAIEmbeddingProvider {
	if model == "" {
		model = "text-embedding-3-small"
	}
	return &OpenAIEmbeddingProvider{client: client, model: model}
}

func (p *OpenAIEmbeddingProvider) Embed(ctx context.Context, texts []string) ([][]float64, error) {
	resp, err := p.client.CreateEmbeddings(ctx, openai.EmbeddingRequest{
		Input: texts,
		Model: openai.EmbeddingModel(p.model),
	})
	if err != nil {
		return nil, fmt.Errorf("创建嵌入失败: %w", err)
	}

	result := make([][]float64, len(resp.Data))
	for i, d := range resp.Data {
		result[i] = d.Embedding
	}
	return result, nil
}

// VectorStore 向量存储（内存实现）
type VectorStore struct {
	chunks   []Chunk
	provider EmbeddingProvider
}

func NewVectorStore(provider EmbeddingProvider) *VectorStore {
	return &VectorStore{
		provider: provider,
	}
}

// AddChunks 添加文本块并生成向量
func (vs *VectorStore) AddChunks(ctx context.Context, chunks []Chunk) error {
	if len(chunks) == 0 {
		return nil
	}

	// 批量生成嵌入
	texts := make([]string, len(chunks))
	for i, c := range chunks {
		texts[i] = c.Content
	}

	// OpenAI embedding API 每次最多处理 2048 条
	batchSize := 100
	var allEmbeddings [][]float64

	for i := 0; i < len(texts); i += batchSize {
		end := i + batchSize
		if end > len(texts) {
			end = len(texts)
		}

		embeddings, err := vs.provider.Embed(ctx, texts[i:end])
		if err != nil {
			return err
		}
		allEmbeddings = append(allEmbeddings, embeddings...)
	}

	// 将嵌入赋值到 chunk
	for i := range chunks {
		chunks[i].Embedding = allEmbeddings[i]
		vs.chunks = append(vs.chunks, chunks[i])
	}

	return nil
}

// Search 相似度检索
func (vs *VectorStore) Search(ctx context.Context, query string, topK int) ([]SearchResult, error) {
	if topK <= 0 {
		topK = 5
	}

	// 生成查询向量
	embeddings, err := vs.provider.Embed(ctx, []string{query})
	if err != nil {
		return nil, err
	}
	queryVec := embeddings[0]

	// 计算与所有块的余弦相似度
	results := make([]SearchResult, 0, len(vs.chunks))
	for _, chunk := range vs.chunks {
		if len(chunk.Embedding) == 0 {
			continue
		}
		score := cosineSimilarity(queryVec, chunk.Embedding)
		results = append(results, SearchResult{
			Chunk: chunk,
			Score: score,
		})
	}

	// 按相似度降序排列
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	// 返回 topK
	if len(results) > topK {
		results = results[:topK]
	}

	return results, nil
}

// ChunkCount 返回存储的块数
func (vs *VectorStore) ChunkCount() int {
	return len(vs.chunks)
}

// cosineSimilarity 计算余弦相似度
func cosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) {
		return 0
	}

	var dotProduct, normA, normB float64
	for i := range a {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}

// FormatSearchResults 格式化检索结果为文本
func FormatSearchResults(results []SearchResult) string {
	var sb strings.Builder
	for i, r := range results {
		if i > 0 {
			sb.WriteString("\n\n")
		}
		sb.WriteString(fmt.Sprintf("[来源: %s]\n%s", r.Chunk.Source, r.Chunk.Content))
	}
	return sb.String()
}
