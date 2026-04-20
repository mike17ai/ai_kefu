package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	OpenAIKey     string
	OpenAIBaseURL string
	Model         string
	Port          string
	SystemPrompt  string

	// 会话管理
	SessionDataDir string
	SessionTTL     int // 分钟
	MaxMessages    int // 单会话最大消息数

	// RAG
	KnowledgeDir   string
	EmbeddingModel string
	RAGTopK        int
	ChunkSize      int
	ChunkOverlap   int
}

var AppConfig *Config

func Load() *Config {
	_ = godotenv.Load()

	AppConfig = &Config{
		OpenAIKey:     getEnv("OPENAI_API_KEY", ""),
		OpenAIBaseURL: getEnv("OPENAI_BASE_URL", "https://api.openai.com/v1"),
		Model:         getEnv("MODEL", "gpt-3.5-turbo"),
		Port:          getEnv("PORT", "8080"),
		SystemPrompt:  getEnv("SYSTEM_PROMPT", "你是一个专业的AI智能客服，请友好、耐心地回答用户的问题。"),

		SessionDataDir: getEnv("SESSION_DATA_DIR", "./data/sessions"),
		SessionTTL:     getEnvInt("SESSION_TTL", 120),
		MaxMessages:    getEnvInt("MAX_MESSAGES", 50),

		KnowledgeDir:   getEnv("KNOWLEDGE_DIR", "./data/knowledge"),
		EmbeddingModel: getEnv("EMBEDDING_MODEL", "text-embedding-3-small"),
		RAGTopK:        getEnvInt("RAG_TOP_K", 3),
		ChunkSize:      getEnvInt("CHUNK_SIZE", 500),
		ChunkOverlap:   getEnvInt("CHUNK_OVERLAP", 50),
	}

	return AppConfig
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if v, err := strconv.Atoi(value); err == nil {
			return v
		}
	}
	return defaultValue
}
