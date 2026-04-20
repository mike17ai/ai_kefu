package chat

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	openai "github.com/sashabaranov/go-openai"
	"ai-customer-service/config"
	"ai-customer-service/rag"
)

// Service AI 聊天服务
type Service struct {
	client     *openai.Client
	sessionMgr *SessionManager
	ragEngine  *rag.Engine
}

func NewService(ragEngine *rag.Engine) *Service {
	cfg := config.AppConfig
	clientConfig := openai.DefaultConfig(cfg.OpenAIKey)
	if cfg.OpenAIBaseURL != "" {
		clientConfig.BaseURL = cfg.OpenAIBaseURL
	}

	ttl := time.Duration(cfg.SessionTTL) * time.Minute

	return &Service{
		client:     openai.NewClientWithConfig(clientConfig),
		sessionMgr: NewSessionManager(cfg.SessionDataDir, ttl, cfg.MaxMessages),
		ragEngine:  ragEngine,
	}
}

// ChatRequest 聊天请求
type ChatRequest struct {
	SessionID string `json:"session_id"`
	Message   string `json:"message"`
}

// ChatResponse 聊天响应
type ChatResponse struct {
	SessionID string `json:"session_id"`
	Reply     string `json:"reply"`
	Sources   []string `json:"sources,omitempty"`
}

// SendMessage 发送消息并获取完整回复
func (s *Service) SendMessage(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	if req.Message == "" {
		return nil, errors.New("消息不能为空")
	}

	session := s.sessionMgr.GetOrCreateSession(req.SessionID, config.AppConfig.SystemPrompt)

	// RAG: 检索相关上下文
	messages := s.buildMessagesWithRAG(ctx, session, req.Message)

	resp, err := s.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model:    config.AppConfig.Model,
		Messages: messages,
	})
	if err != nil {
		return nil, fmt.Errorf("AI 服务请求失败: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, errors.New("AI 服务返回空响应")
	}

	reply := resp.Choices[0].Message.Content
	session.AddMessage(openai.ChatMessageRoleUser, req.Message)
	session.AddMessage(openai.ChatMessageRoleAssistant, reply)

	chatResp := &ChatResponse{
		SessionID: req.SessionID,
		Reply:     reply,
	}

	return chatResp, nil
}

// StreamMessage 发送消息并以流式方式返回
func (s *Service) StreamMessage(ctx context.Context, req ChatRequest, callback func(chunk string)) error {
	if req.Message == "" {
		return errors.New("消息不能为空")
	}

	session := s.sessionMgr.GetOrCreateSession(req.SessionID, config.AppConfig.SystemPrompt)

	// RAG: 检索相关上下文
	messages := s.buildMessagesWithRAG(ctx, session, req.Message)

	stream, err := s.client.CreateChatCompletionStream(ctx, openai.ChatCompletionRequest{
		Model:    config.AppConfig.Model,
		Messages: messages,
		Stream:   true,
	})
	if err != nil {
		return fmt.Errorf("AI 流式服务请求失败: %w", err)
	}
	defer stream.Close()

	var fullReply string
	for {
		response, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("读取流式响应失败: %w", err)
		}

		if len(response.Choices) > 0 {
			chunk := response.Choices[0].Delta.Content
			if chunk != "" {
				fullReply += chunk
				callback(chunk)
			}
		}
	}

	session.AddMessage(openai.ChatMessageRoleUser, req.Message)
	session.AddMessage(openai.ChatMessageRoleAssistant, fullReply)
	return nil
}

// buildMessagesWithRAG 构建包含 RAG 上下文的消息列表
func (s *Service) buildMessagesWithRAG(ctx context.Context, session *Session, query string) []openai.ChatCompletionMessage {
	cfg := config.AppConfig
	messages := session.GetTruncatedMessages(cfg.MaxMessages)

	// 如果 RAG 引擎可用，检索相关文档
	if s.ragEngine != nil && s.ragEngine.IsInitialized() {
		ragContext, err := s.ragEngine.BuildContext(ctx, query)
		if err == nil && ragContext != "" {
			// 在系统提示之后插入 RAG 上下文
			systemMsg := messages[0]
			enhancedSystem := systemMsg.Content + "\n\n" + ragContext

			newMessages := make([]openai.ChatCompletionMessage, len(messages))
			copy(newMessages, messages)
			newMessages[0] = openai.ChatCompletionMessage{
				Role:    openai.ChatMessageRoleSystem,
				Content: enhancedSystem,
			}
			return newMessages
		}
	}

	return messages
}

// ClearSession 清除会话历史
func (s *Service) ClearSession(sessionID string) {
	session := s.sessionMgr.GetOrCreateSession(sessionID, config.AppConfig.SystemPrompt)
	session.Clear(config.AppConfig.SystemPrompt)
}

// ListSessions 列出所有会话
func (s *Service) ListSessions() []SessionMeta {
	return s.sessionMgr.ListSessions()
}

// DeleteSession 删除会话
func (s *Service) DeleteSession(sessionID string) bool {
	return s.sessionMgr.DeleteSession(sessionID)
}

// GetSessionHistory 获取会话历史
func (s *Service) GetSessionHistory(sessionID string) []openai.ChatCompletionMessage {
	return s.sessionMgr.GetSessionHistory(sessionID)
}

// UpdateSessionMeta 更新会话元数据
func (s *Service) UpdateSessionMeta(sessionID, title, userID string) {
	s.sessionMgr.UpdateSessionMeta(sessionID, title, userID)
}

// Close 关闭服务（持久化会话）
func (s *Service) Close() {
	s.sessionMgr.Close()
}
