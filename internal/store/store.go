package store

import (
	"database/sql"
	"fmt"
	"time"

	"chat-team/internal/models"

	_ "github.com/mattn/go-sqlite3"
)

// Store 本地数据存储
type Store struct {
	db *sql.DB
}

// NewStore 创建数据存储
func NewStore(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := initTables(db); err != nil {
		return nil, fmt.Errorf("failed to initialize tables: %w", err)
	}

	return &Store{db: db}, nil
}

// initTables 初始化数据库表
func initTables(db *sql.DB) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS ai_roles (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			avatar TEXT,
			description TEXT,
			provider TEXT NOT NULL,
			model TEXT NOT NULL,
			api_key TEXT NOT NULL,
			base_url TEXT,
			system_prompt TEXT,
			color TEXT,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS chat_messages (
			id TEXT PRIMARY KEY,
			role_id TEXT,
			content TEXT NOT NULL,
			timestamp DATETIME NOT NULL,
			FOREIGN KEY (role_id) REFERENCES ai_roles(id)
		)`,
	}

	for _, q := range queries {
		if _, err := db.Exec(q); err != nil {
			return fmt.Errorf("failed to execute query: %w", err)
		}
	}

	return nil
}

// ====== AI 角色 ======

func (s *Store) SaveAIRole(role *models.AIRole) error {
	now := time.Now()
	if role.CreatedAt == nil {
		role.CreatedAt = &now
	}
	role.UpdatedAt = &now

	query := `INSERT OR REPLACE INTO ai_roles
		(id, name, avatar, description, provider, model, api_key, base_url, system_prompt, color, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := s.db.Exec(query,
		role.ID, role.Name, role.Avatar, role.Description,
		role.Provider, role.Model, role.APIKey, role.BaseURL,
		role.SystemPrompt, role.Color, *role.CreatedAt, *role.UpdatedAt,
	)
	return err
}

func (s *Store) DeleteAIRole(id string) error {
	_, err := s.db.Exec("DELETE FROM ai_roles WHERE id = ?", id)
	return err
}

func (s *Store) GetAIRoles() ([]*models.AIRole, error) {
	rows, err := s.db.Query(`SELECT id, name, avatar, description, provider, model, api_key, base_url, system_prompt, color, created_at, updated_at FROM ai_roles`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []*models.AIRole
	for rows.Next() {
		var r models.AIRole
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&r.ID, &r.Name, &r.Avatar, &r.Description, &r.Provider, &r.Model, &r.APIKey, &r.BaseURL, &r.SystemPrompt, &r.Color, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		r.CreatedAt = &createdAt
		r.UpdatedAt = &updatedAt
		roles = append(roles, &r)
	}
	return roles, nil
}

// ====== 消息 ======

func (s *Store) SaveMessage(msg *models.ChatMessage) error {
	if msg.Timestamp == nil {
		now := time.Now()
		msg.Timestamp = &now
	}
	query := `INSERT OR REPLACE INTO chat_messages (id, role_id, content, timestamp) VALUES (?, ?, ?, ?)`
	_, err := s.db.Exec(query, msg.ID, msg.RoleID, msg.Content, *msg.Timestamp)
	return err
}

func (s *Store) GetMessages(limit int) ([]models.ChatMessage, error) {
	query := `SELECT id, role_id, content, timestamp FROM chat_messages ORDER BY timestamp ASC LIMIT ?`

	rows, err := s.db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []models.ChatMessage
	for rows.Next() {
		var msg models.ChatMessage
		var ts time.Time
		if err := rows.Scan(&msg.ID, &msg.RoleID, &msg.Content, &ts); err != nil {
			return nil, err
		}
		msg.Timestamp = &ts
		messages = append(messages, msg)
	}
	return messages, nil
}

func (s *Store) ClearMessages() error {
	_, err := s.db.Exec("DELETE FROM chat_messages")
	return err
}

func (s *Store) Close() error {
	return s.db.Close()
}

func GenerateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

func Now() time.Time {
	return time.Now()
}
