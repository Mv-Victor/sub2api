package handler

import (
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// ChatHandler handles chat session and message CRUD operations.
// NOTE: Actual AI inference (chat completions, image generation) is performed
// directly by the frontend against /v1/chat/completions and
// /v1/images/generations — this handler only manages conversation history.
type ChatHandler struct {
	chatService    *service.ChatService
	settingService *service.SettingService
}

// NewChatHandler creates a new ChatHandler.
func NewChatHandler(chatService *service.ChatService, settingService *service.SettingService) *ChatHandler {
	return &ChatHandler{
		chatService:    chatService,
		settingService: settingService,
	}
}

// isChatEnabled is a helper that returns false when the chat feature flag is
// disabled, writing a 403 response.
func (h *ChatHandler) isChatEnabled(c *gin.Context) bool {
	settings, err := h.settingService.GetPublicSettings(c.Request.Context())
	if err != nil || !settings.ChatEnabled {
		response.Forbidden(c, "Chat feature is disabled")
		return false
	}
	return true
}

// ---------- Request / Response DTOs ----------

type createSessionRequest struct {
	Title    string `json:"title"`
	Model    string `json:"model"`
	APIKeyID *int64 `json:"api_key_id"`
}

type updateSessionRequest struct {
	Title    *string `json:"title"`
	Model    *string `json:"model"`
	APIKeyID *int64  `json:"api_key_id"`
	Pinned   *bool   `json:"pinned"`
}

type appendMessagesRequest struct {
	Messages []appendMessageItem `json:"messages" binding:"required"`
}

type appendMessageItem struct {
	Role             string                  `json:"role"`
	Content          string                  `json:"content"`
	Images           []service.ChatImageRef  `json:"images"`
	Model            string                  `json:"model"`
	PromptTokens     *int                    `json:"prompt_tokens"`
	CompletionTokens *int                    `json:"completion_tokens"`
}

// ---------- Session endpoints ----------

// ListSessions handles GET /api/v1/user/chat/sessions
func (h *ChatHandler) ListSessions(c *gin.Context) {
	if !h.isChatEnabled(c) {
		return
	}
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	sessions, err := h.chatService.ListSessions(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, sessions)
}

// CreateSession handles POST /api/v1/user/chat/sessions
func (h *ChatHandler) CreateSession(c *gin.Context) {
	if !h.isChatEnabled(c) {
		return
	}
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var req createSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	sess, err := h.chatService.CreateSession(c.Request.Context(), subject.UserID, req.Title, req.Model, req.APIKeyID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, sess)
}

// UpdateSession handles PATCH /api/v1/user/chat/sessions/:id
func (h *ChatHandler) UpdateSession(c *gin.Context) {
	if !h.isChatEnabled(c) {
		return
	}
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	sessionID, err := parseSessionID(c)
	if err != nil {
		response.BadRequest(c, "Invalid session ID")
		return
	}
	var req updateSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	updated, err := h.chatService.UpdateSession(c.Request.Context(), subject.UserID, sessionID, service.UpdateChatSessionRequest{
		Title:    req.Title,
		Model:    req.Model,
		APIKeyID: req.APIKeyID,
		Pinned:   req.Pinned,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, updated)
}

// DeleteSession handles DELETE /api/v1/user/chat/sessions/:id
func (h *ChatHandler) DeleteSession(c *gin.Context) {
	if !h.isChatEnabled(c) {
		return
	}
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	sessionID, err := parseSessionID(c)
	if err != nil {
		response.BadRequest(c, "Invalid session ID")
		return
	}
	if err := h.chatService.DeleteSession(c.Request.Context(), subject.UserID, sessionID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"message": "ok"})
}

// ---------- Message endpoints ----------

// ListMessages handles GET /api/v1/user/chat/sessions/:id/messages
func (h *ChatHandler) ListMessages(c *gin.Context) {
	if !h.isChatEnabled(c) {
		return
	}
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	sessionID, err := parseSessionID(c)
	if err != nil {
		response.BadRequest(c, "Invalid session ID")
		return
	}
	msgs, err := h.chatService.ListMessages(c.Request.Context(), subject.UserID, sessionID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, msgs)
}

// AppendMessages handles POST /api/v1/user/chat/sessions/:id/messages
func (h *ChatHandler) AppendMessages(c *gin.Context) {
	if !h.isChatEnabled(c) {
		return
	}
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	sessionID, err := parseSessionID(c)
	if err != nil {
		response.BadRequest(c, "Invalid session ID")
		return
	}
	var req appendMessagesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	msgs := make([]service.ChatMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		msg := service.ChatMessage{
			Role:             m.Role,
			Content:          m.Content,
			Images:           m.Images,
			Model:            m.Model,
			PromptTokens:     m.PromptTokens,
			CompletionTokens: m.CompletionTokens,
		}
		if msg.Images == nil {
			msg.Images = []service.ChatImageRef{}
		}
		msgs = append(msgs, msg)
	}
	if err := h.chatService.AppendMessages(c.Request.Context(), subject.UserID, sessionID, msgs); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"message": "ok"})
}

// ClearMessages handles DELETE /api/v1/user/chat/sessions/:id/messages
func (h *ChatHandler) ClearMessages(c *gin.Context) {
	if !h.isChatEnabled(c) {
		return
	}
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	sessionID, err := parseSessionID(c)
	if err != nil {
		response.BadRequest(c, "Invalid session ID")
		return
	}
	if err := h.chatService.ClearMessages(c.Request.Context(), subject.UserID, sessionID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"message": "ok"})
}

// ---------- helpers ----------

func parseSessionID(c *gin.Context) (int64, error) {
	return strconv.ParseInt(c.Param("id"), 10, 64)
}
