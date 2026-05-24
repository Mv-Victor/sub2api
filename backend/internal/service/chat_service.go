package service

import (
	"context"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// Chat-related domain errors.
var (
	ErrChatSessionNotFound = infraerrors.NotFound("CHAT_SESSION_NOT_FOUND", "chat session not found")
	ErrChatForbidden       = infraerrors.Forbidden("CHAT_DISABLED", "chat feature is disabled")
)

// ChatSession represents a conversation session.
type ChatSession struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Title     string    `json:"title"`
	Model     string    `json:"model"`
	APIKeyID  *int64    `json:"api_key_id,omitempty"`
	Pinned    bool      `json:"pinned"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ChatImageRef describes an image attached to a message.
// Type is "input" (user-uploaded) or "output" (AI-generated).
type ChatImageRef struct {
	Type    string `json:"type"`               // "input" | "output"
	URL     string `json:"url,omitempty"`      // remote URL
	DataURL string `json:"data_url,omitempty"` // base64 data URL (input images)
}

// ChatMessage represents a single message in a chat session.
type ChatMessage struct {
	ID               int64          `json:"id"`
	SessionID        int64          `json:"session_id"`
	Role             string         `json:"role"` // user | assistant | system
	Content          string         `json:"content"`
	Images           []ChatImageRef `json:"images"`
	Model            string         `json:"model,omitempty"`
	PromptTokens     *int           `json:"prompt_tokens,omitempty"`
	CompletionTokens *int           `json:"completion_tokens,omitempty"`
	CreatedAt        time.Time      `json:"created_at"`
}

// UpdateChatSessionRequest carries the optional patch fields.
type UpdateChatSessionRequest struct {
	Title    *string `json:"title"`
	Model    *string `json:"model"`
	APIKeyID *int64  `json:"api_key_id"` // send 0 to clear
	Pinned   *bool   `json:"pinned"`
}

// ChatRepository is the persistence interface for chat data.
type ChatRepository interface {
	// Sessions
	ListSessions(ctx context.Context, userID int64) ([]ChatSession, error)
	CreateSession(ctx context.Context, s *ChatSession) error
	GetSession(ctx context.Context, id int64) (*ChatSession, error)
	UpdateSession(ctx context.Context, s *ChatSession) error
	DeleteSession(ctx context.Context, id int64) error

	// Messages
	ListMessages(ctx context.Context, sessionID int64, limit int) ([]ChatMessage, error)
	AppendMessages(ctx context.Context, msgs []ChatMessage) error
	ClearMessages(ctx context.Context, sessionID int64) error
}

// ChatService handles chat session and message business logic.
type ChatService struct {
	repo ChatRepository
}

// NewChatService creates a new ChatService.
func NewChatService(repo ChatRepository) *ChatService {
	return &ChatService{repo: repo}
}

// --- Sessions ---

// ListSessions returns all sessions for a user, ordered by pinned then updated_at desc.
func (s *ChatService) ListSessions(ctx context.Context, userID int64) ([]ChatSession, error) {
	return s.repo.ListSessions(ctx, userID)
}

// CreateSession creates a new chat session for the given user.
func (s *ChatService) CreateSession(ctx context.Context, userID int64, title, model string, apiKeyID *int64) (*ChatSession, error) {
	if title == "" {
		title = "New Chat"
	}
	if model == "" {
		model = "gpt-4o-mini"
	}
	sess := &ChatSession{
		UserID:    userID,
		Title:     title,
		Model:     model,
		APIKeyID:  apiKeyID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.repo.CreateSession(ctx, sess); err != nil {
		return nil, err
	}
	return sess, nil
}

// UpdateSession applies a patch to an existing session, enforcing ownership.
func (s *ChatService) UpdateSession(ctx context.Context, userID, sessionID int64, req UpdateChatSessionRequest) (*ChatSession, error) {
	sess, err := s.repo.GetSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if sess.UserID != userID {
		return nil, ErrChatSessionNotFound
	}
	if req.Title != nil {
		sess.Title = *req.Title
	}
	if req.Model != nil {
		sess.Model = *req.Model
	}
	if req.APIKeyID != nil {
		if *req.APIKeyID == 0 {
			sess.APIKeyID = nil
		} else {
			v := *req.APIKeyID
			sess.APIKeyID = &v
		}
	}
	if req.Pinned != nil {
		sess.Pinned = *req.Pinned
	}
	sess.UpdatedAt = time.Now()
	if err := s.repo.UpdateSession(ctx, sess); err != nil {
		return nil, err
	}
	return sess, nil
}

// DeleteSession deletes a session if it belongs to the given user.
func (s *ChatService) DeleteSession(ctx context.Context, userID, sessionID int64) error {
	sess, err := s.repo.GetSession(ctx, sessionID)
	if err != nil {
		return err
	}
	if sess.UserID != userID {
		return ErrChatSessionNotFound
	}
	return s.repo.DeleteSession(ctx, sessionID)
}

// --- Messages ---

// ListMessages returns messages for a session, enforcing ownership.
// At most 200 messages are returned.
func (s *ChatService) ListMessages(ctx context.Context, userID, sessionID int64) ([]ChatMessage, error) {
	sess, err := s.repo.GetSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if sess.UserID != userID {
		return nil, ErrChatSessionNotFound
	}
	return s.repo.ListMessages(ctx, sessionID, 200)
}

// AppendMessages saves a batch of messages, enforcing ownership and bumping updated_at.
func (s *ChatService) AppendMessages(ctx context.Context, userID, sessionID int64, msgs []ChatMessage) error {
	sess, err := s.repo.GetSession(ctx, sessionID)
	if err != nil {
		return err
	}
	if sess.UserID != userID {
		return ErrChatSessionNotFound
	}
	if len(msgs) == 0 {
		return nil
	}
	now := time.Now()
	for i := range msgs {
		msgs[i].SessionID = sessionID
		if msgs[i].CreatedAt.IsZero() {
			msgs[i].CreatedAt = now
		}
	}
	// Bump session updated_at (best-effort).
	sess.UpdatedAt = now
	_ = s.repo.UpdateSession(ctx, sess)
	return s.repo.AppendMessages(ctx, msgs)
}

// ClearMessages deletes all messages for a session, enforcing ownership.
func (s *ChatService) ClearMessages(ctx context.Context, userID, sessionID int64) error {
	sess, err := s.repo.GetSession(ctx, sessionID)
	if err != nil {
		return err
	}
	if sess.UserID != userID {
		return ErrChatSessionNotFound
	}
	return s.repo.ClearMessages(ctx, sessionID)
}
