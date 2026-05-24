package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

// chatRepository implements service.ChatRepository using raw SQL against the
// chat_sessions / chat_messages tables added in migration 136.
type chatRepository struct {
	client *dbent.Client
}

// NewChatRepository creates a ChatRepository backed by the given ent client.
func NewChatRepository(client *dbent.Client) service.ChatRepository {
	return &chatRepository{client: client}
}

// ---------- Sessions ----------

func (r *chatRepository) ListSessions(ctx context.Context, userID int64) ([]service.ChatSession, error) {
	rows, err := r.client.QueryContext(ctx, `
SELECT id, user_id, title, model, api_key_id, pinned, created_at, updated_at
FROM   chat_sessions
WHERE  user_id = $1
ORDER  BY pinned DESC, updated_at DESC
LIMIT  200
`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []service.ChatSession
	for rows.Next() {
		var s service.ChatSession
		var apiKeyID sql.NullInt64
		if err := rows.Scan(&s.ID, &s.UserID, &s.Title, &s.Model, &apiKeyID, &s.Pinned, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		if apiKeyID.Valid {
			v := apiKeyID.Int64
			s.APIKeyID = &v
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if out == nil {
		out = []service.ChatSession{}
	}
	return out, nil
}

func (r *chatRepository) CreateSession(ctx context.Context, s *service.ChatSession) error {
	var apiKeyID interface{}
	if s.APIKeyID != nil {
		apiKeyID = *s.APIKeyID
	}
	rows, err := r.client.QueryContext(ctx, `
INSERT INTO chat_sessions (user_id, title, model, api_key_id, pinned, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id
`, s.UserID, s.Title, s.Model, apiKeyID, s.Pinned, s.CreatedAt, s.UpdatedAt)
	if err != nil {
		return err
	}
	defer rows.Close()
	if !rows.Next() {
		return rows.Err()
	}
	return rows.Scan(&s.ID)
}

func (r *chatRepository) GetSession(ctx context.Context, id int64) (*service.ChatSession, error) {
	rows, err := r.client.QueryContext(ctx, `
SELECT id, user_id, title, model, api_key_id, pinned, created_at, updated_at
FROM   chat_sessions
WHERE  id = $1
`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, infraerrors.NotFound("CHAT_SESSION_NOT_FOUND", "chat session not found")
	}
	var s service.ChatSession
	var apiKeyID sql.NullInt64
	if err := rows.Scan(&s.ID, &s.UserID, &s.Title, &s.Model, &apiKeyID, &s.Pinned, &s.CreatedAt, &s.UpdatedAt); err != nil {
		return nil, err
	}
	if apiKeyID.Valid {
		v := apiKeyID.Int64
		s.APIKeyID = &v
	}
	return &s, nil
}

func (r *chatRepository) UpdateSession(ctx context.Context, s *service.ChatSession) error {
	var apiKeyID interface{}
	if s.APIKeyID != nil {
		apiKeyID = *s.APIKeyID
	}
	_, err := r.client.ExecContext(ctx, `
UPDATE chat_sessions
SET    title = $1, model = $2, api_key_id = $3, pinned = $4, updated_at = $5
WHERE  id = $6
`, s.Title, s.Model, apiKeyID, s.Pinned, s.UpdatedAt, s.ID)
	return err
}

func (r *chatRepository) DeleteSession(ctx context.Context, id int64) error {
	_, err := r.client.ExecContext(ctx, `DELETE FROM chat_sessions WHERE id = $1`, id)
	return err
}

// ---------- Messages ----------

func (r *chatRepository) ListMessages(ctx context.Context, sessionID int64, limit int) ([]service.ChatMessage, error) {
	rows, err := r.client.QueryContext(ctx, `
SELECT id, session_id, role, content, images, model, prompt_tokens, completion_tokens, created_at
FROM   chat_messages
WHERE  session_id = $1
ORDER  BY created_at, id
LIMIT  $2
`, sessionID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []service.ChatMessage
	for rows.Next() {
		var m service.ChatMessage
		var imagesJSON []byte
		var model sql.NullString
		var promptTokens, completionTokens sql.NullInt64
		if err := rows.Scan(
			&m.ID, &m.SessionID, &m.Role, &m.Content, &imagesJSON,
			&model, &promptTokens, &completionTokens, &m.CreatedAt,
		); err != nil {
			return nil, err
		}
		if model.Valid {
			m.Model = model.String
		}
		if promptTokens.Valid {
			v := int(promptTokens.Int64)
			m.PromptTokens = &v
		}
		if completionTokens.Valid {
			v := int(completionTokens.Int64)
			m.CompletionTokens = &v
		}
		if len(imagesJSON) > 0 && string(imagesJSON) != "[]" {
			_ = json.Unmarshal(imagesJSON, &m.Images)
		}
		if m.Images == nil {
			m.Images = []service.ChatImageRef{}
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if out == nil {
		out = []service.ChatMessage{}
	}
	return out, nil
}

func (r *chatRepository) AppendMessages(ctx context.Context, msgs []service.ChatMessage) error {
	if len(msgs) == 0 {
		return nil
	}
	for _, m := range msgs {
		imagesJSON, err := json.Marshal(m.Images)
		if err != nil {
			imagesJSON = []byte("[]")
		}
		var modelVal interface{}
		if m.Model != "" {
			modelVal = m.Model
		}
		var promptTokens, completionTokens interface{}
		if m.PromptTokens != nil {
			promptTokens = *m.PromptTokens
		}
		if m.CompletionTokens != nil {
			completionTokens = *m.CompletionTokens
		}
		createdAt := m.CreatedAt
		if createdAt.IsZero() {
			createdAt = time.Now()
		}
		_, err = r.client.ExecContext(ctx, `
INSERT INTO chat_messages (session_id, role, content, images, model, prompt_tokens, completion_tokens, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
`, m.SessionID, m.Role, m.Content, imagesJSON, modelVal, promptTokens, completionTokens, createdAt)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *chatRepository) ClearMessages(ctx context.Context, sessionID int64) error {
	_, err := r.client.ExecContext(ctx, `DELETE FROM chat_messages WHERE session_id = $1`, sessionID)
	return err
}
