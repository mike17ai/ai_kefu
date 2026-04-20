package chat

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	openai "github.com/sashabaranov/go-openai"
)

// SessionMeta 会话元数据
type SessionMeta struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	UserID    string    `json:"user_id,omitempty"`
	Title     string    `json:"title,omitempty"`
}

// Session 代表一个用户的对话会话
type Session struct {
	Meta     SessionMeta
	Messages []openai.ChatCompletionMessage
	mu       sync.Mutex
}

// SessionManager 管理所有用户会话
type SessionManager struct {
	sessions    map[string]*Session
	mu          sync.RWMutex
	dataDir     string        // 持久化目录
	ttl         time.Duration // 会话过期时间
	maxMessages int           // 单会话最大消息数（不含系统提示）
	stopClean   chan struct{}
}

func NewSessionManager(dataDir string, ttl time.Duration, maxMessages int) *SessionManager {
	sm := &SessionManager{
		sessions:    make(map[string]*Session),
		dataDir:     dataDir,
		ttl:         ttl,
		maxMessages: maxMessages,
		stopClean:   make(chan struct{}),
	}

	// 确保持久化目录存在
	if sm.dataDir != "" {
		os.MkdirAll(sm.dataDir, 0755)
		sm.loadFromDisk()
	}

	// 启动定期清理和持久化
	go sm.backgroundLoop()

	return sm
}

// Close 停止后台任务
func (sm *SessionManager) Close() {
	close(sm.stopClean)
	sm.persistAll()
}

// GetOrCreateSession 获取或创建会话
func (sm *SessionManager) GetOrCreateSession(sessionID string, systemPrompt string) *Session {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if session, exists := sm.sessions[sessionID]; exists {
		session.Meta.UpdatedAt = time.Now()
		return session
	}

	session := &Session{
		Meta: SessionMeta{
			ID:        sessionID,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleSystem,
				Content: systemPrompt,
			},
		},
	}
	sm.sessions[sessionID] = session
	return session
}

// AddMessage 添加消息到会话
func (s *Session) AddMessage(role, content string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Messages = append(s.Messages, openai.ChatCompletionMessage{
		Role:    role,
		Content: content,
	})
	s.Meta.UpdatedAt = time.Now()
}

// GetMessages 获取会话中的所有消息
func (s *Session) GetMessages() []openai.ChatCompletionMessage {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := make([]openai.ChatCompletionMessage, len(s.Messages))
	copy(cp, s.Messages)
	return cp
}

// GetTruncatedMessages 获取截断后的消息（保留系统提示 + 最近 N 条）
func (s *Session) GetTruncatedMessages(maxMessages int) []openai.ChatCompletionMessage {
	s.mu.Lock()
	defer s.mu.Unlock()

	if maxMessages <= 0 || len(s.Messages)-1 <= maxMessages {
		cp := make([]openai.ChatCompletionMessage, len(s.Messages))
		copy(cp, s.Messages)
		return cp
	}

	// 保留系统提示 + 最近 maxMessages 条
	result := make([]openai.ChatCompletionMessage, 0, 1+maxMessages)
	result = append(result, s.Messages[0]) // 系统提示
	start := len(s.Messages) - maxMessages
	result = append(result, s.Messages[start:]...)
	return result
}

// Clear 清空会话历史（保留系统提示）
func (s *Session) Clear(systemPrompt string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Messages = []openai.ChatCompletionMessage{
		{
			Role:    openai.ChatMessageRoleSystem,
			Content: systemPrompt,
		},
	}
	s.Meta.UpdatedAt = time.Now()
}

// MessageCount 获取消息数量（不含系统提示）
func (s *Session) MessageCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.Messages) - 1
}

// --- 会话列表管理 ---

// ListSessions 列出所有会话元数据
func (sm *SessionManager) ListSessions() []SessionMeta {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	result := make([]SessionMeta, 0, len(sm.sessions))
	for _, s := range sm.sessions {
		s.mu.Lock()
		result = append(result, s.Meta)
		s.mu.Unlock()
	}
	return result
}

// DeleteSession 删除会话
func (sm *SessionManager) DeleteSession(sessionID string) bool {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if _, exists := sm.sessions[sessionID]; exists {
		delete(sm.sessions, sessionID)
		if sm.dataDir != "" {
			os.Remove(sm.sessionPath(sessionID))
		}
		return true
	}
	return false
}

// GetSession 获取已有会话（不创建）
func (sm *SessionManager) GetSession(sessionID string) *Session {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return sm.sessions[sessionID]
}

// GetSessionHistory 获取会话历史（不含系统提示）
func (sm *SessionManager) GetSessionHistory(sessionID string) []openai.ChatCompletionMessage {
	sm.mu.RLock()
	session, exists := sm.sessions[sessionID]
	sm.mu.RUnlock()

	if !exists {
		return nil
	}

	session.mu.Lock()
	defer session.mu.Unlock()
	if len(session.Messages) <= 1 {
		return nil
	}
	history := make([]openai.ChatCompletionMessage, len(session.Messages)-1)
	copy(history, session.Messages[1:])
	return history
}

// UpdateSessionMeta 更新会话元数据
func (sm *SessionManager) UpdateSessionMeta(sessionID string, title string, userID string) {
	session := sm.GetOrCreateSession(sessionID, "")
	session.mu.Lock()
	if title != "" {
		session.Meta.Title = title
	}
	if userID != "" {
		session.Meta.UserID = userID
	}
	session.Meta.UpdatedAt = time.Now()
	session.mu.Unlock()
}

// --- 持久化 ---

type sessionDTO struct {
	Meta     SessionMeta                      `json:"meta"`
	Messages []openai.ChatCompletionMessage   `json:"messages"`
}

func (sm *SessionManager) sessionPath(id string) string {
	return filepath.Join(sm.dataDir, id+".json")
}

func (sm *SessionManager) persistSession(session *Session) {
	if sm.dataDir == "" {
		return
	}

	session.mu.Lock()
	dto := sessionDTO{
		Meta:     session.Meta,
		Messages: session.Messages,
	}
	session.mu.Unlock()

	data, err := json.MarshalIndent(dto, "", "  ")
	if err != nil {
		return
	}
	os.WriteFile(sm.sessionPath(session.Meta.ID), data, 0644)
}

func (sm *SessionManager) persistAll() {
	if sm.dataDir == "" {
		return
	}
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	for _, session := range sm.sessions {
		sm.persistSession(session)
	}
}

func (sm *SessionManager) loadFromDisk() {
	if sm.dataDir == "" {
		return
	}

	entries, err := os.ReadDir(sm.dataDir)
	if err != nil {
		return
	}

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		data, err := os.ReadFile(filepath.Join(sm.dataDir, entry.Name()))
		if err != nil {
			continue
		}

		var dto sessionDTO
		if err := json.Unmarshal(data, &dto); err != nil {
			continue
		}

		session := &Session{
			Meta:     dto.Meta,
			Messages: dto.Messages,
		}
		sm.sessions[dto.Meta.ID] = session
	}
}

// --- 后台任务 ---

func (sm *SessionManager) backgroundLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-sm.stopClean:
			return
		case <-ticker.C:
			sm.cleanupExpired()
			sm.persistAll()
		}
	}
}

func (sm *SessionManager) cleanupExpired() {
	if sm.ttl <= 0 {
		return
	}

	sm.mu.Lock()
	defer sm.mu.Unlock()

	now := time.Now()
	for id, session := range sm.sessions {
		session.mu.Lock()
		if now.Sub(session.Meta.UpdatedAt) > sm.ttl {
			delete(sm.sessions, id)
			if sm.dataDir != "" {
				os.Remove(sm.sessionPath(id))
			}
		}
		session.mu.Unlock()
	}
}
