package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"ai-customer-service/chat"
	"ai-customer-service/rag"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// Handler HTTP 请求处理器
type Handler struct {
	chatService *chat.Service
	ragEngine   *rag.Engine
}

func NewHandler(chatService *chat.Service, ragEngine *rag.Engine) *Handler {
	return &Handler{
		chatService: chatService,
		ragEngine:   ragEngine,
	}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(r *gin.Engine) {
	// 页面
	r.GET("/", h.index)

	// 聊天 API
	r.POST("/api/chat", h.chat)
	r.GET("/api/chat/stream", h.chatStream)

	// 会话管理 API
	r.GET("/api/sessions", h.listSessions)
	r.GET("/api/sessions/:id", h.getSession)
	r.DELETE("/api/sessions/:id", h.deleteSession)
	r.POST("/api/sessions/:id/clear", h.clearSession)
	r.PUT("/api/sessions/:id/meta", h.updateSessionMeta)

	// RAG 知识库 API
	r.GET("/api/knowledge/status", h.knowledgeStatus)
	r.POST("/api/knowledge/rebuild", h.rebuildKnowledge)
	r.POST("/api/knowledge/query", h.queryKnowledge)
}

// index 返回前端页面
func (h *Handler) index(c *gin.Context) {
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, indexHTML)
}

// chat 普通聊天接口
func (h *Handler) chat(c *gin.Context) {
	var req chat.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数无效"})
		return
	}
	if req.SessionID == "" {
		req.SessionID = generateSessionID()
	}

	resp, err := h.chatService.SendMessage(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// chatStream WebSocket 流式聊天接口
func (h *Handler) chatStream(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			break
		}

		var req chat.ChatRequest
		if err := json.Unmarshal(message, &req); err != nil {
			conn.WriteJSON(gin.H{"error": "消息格式无效"})
			continue
		}

		if req.SessionID == "" {
			req.SessionID = generateSessionID()
		}

		// 发送会话 ID
		conn.WriteJSON(gin.H{"type": "session", "session_id": req.SessionID})

		err = h.chatService.StreamMessage(c.Request.Context(), req, func(chunk string) {
			conn.WriteJSON(gin.H{
				"type":  "chunk",
				"chunk": chunk,
			})
		})

		if err != nil {
			conn.WriteJSON(gin.H{"type": "error", "error": err.Error()})
			continue
		}

		conn.WriteJSON(gin.H{"type": "done"})
	}
}

// --- 会话管理 ---

// listSessions 列出所有会话
func (h *Handler) listSessions(c *gin.Context) {
	sessions := h.chatService.ListSessions()
	c.JSON(http.StatusOK, gin.H{"sessions": sessions})
}

// getSession 获取会话详情（含历史）
func (h *Handler) getSession(c *gin.Context) {
	id := c.Param("id")
	history := h.chatService.GetSessionHistory(id)
	if history == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "会话不存在"})
		return
	}

	// 转换为简洁格式
	type msgItem struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	var items []msgItem
	for _, m := range history {
		items = append(items, msgItem{Role: m.Role, Content: m.Content})
	}

	c.JSON(http.StatusOK, gin.H{"session_id": id, "messages": items})
}

// deleteSession 删除会话
func (h *Handler) deleteSession(c *gin.Context) {
	id := c.Param("id")
	if h.chatService.DeleteSession(id) {
		c.JSON(http.StatusOK, gin.H{"message": "会话已删除"})
	} else {
		c.JSON(http.StatusNotFound, gin.H{"error": "会话不存在"})
	}
}

// clearSession 清除会话历史
func (h *Handler) clearSession(c *gin.Context) {
	id := c.Param("id")
	h.chatService.ClearSession(id)
	c.JSON(http.StatusOK, gin.H{"message": "会话已清除"})
}

// updateSessionMeta 更新会话元数据
func (h *Handler) updateSessionMeta(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Title  string `json:"title"`
		UserID string `json:"user_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数无效"})
		return
	}
	h.chatService.UpdateSessionMeta(id, req.Title, req.UserID)
	c.JSON(http.StatusOK, gin.H{"message": "会话元数据已更新"})
}

// --- RAG 知识库 ---

// knowledgeStatus 获取知识库状态
func (h *Handler) knowledgeStatus(c *gin.Context) {
	status := gin.H{
		"initialized":  h.ragEngine != nil && h.ragEngine.IsInitialized(),
		"chunk_count":  0,
	}
	if h.ragEngine != nil {
		status["chunk_count"] = h.ragEngine.ChunkCount()
	}
	c.JSON(http.StatusOK, status)
}

// rebuildKnowledge 重建知识库索引
func (h *Handler) rebuildKnowledge(c *gin.Context) {
	if h.ragEngine == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "RAG 引擎未配置"})
		return
	}

	if err := h.ragEngine.Initialize(c.Request.Context()); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "重建失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "知识库索引已重建",
		"initialized": h.ragEngine.IsInitialized(),
		"chunk_count": h.ragEngine.ChunkCount(),
	})
}

// queryKnowledge 直接查询知识库
func (h *Handler) queryKnowledge(c *gin.Context) {
	var req struct {
		Query string `json:"query"`
		TopK  int    `json:"top_k"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数无效"})
		return
	}

	if h.ragEngine == nil || !h.ragEngine.IsInitialized() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "知识库未初始化"})
		return
	}

	if req.TopK <= 0 {
		req.TopK = 5
	}

	results, err := h.ragEngine.Query(c.Request.Context(), req.Query, req.TopK)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"results": results})
}

func generateSessionID() string {
	return fmt.Sprintf("sess_%d", time.Now().UnixNano())
}
