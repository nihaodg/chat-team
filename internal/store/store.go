package store

import (
	"database/sql"
	"fmt"
	"time"

	"aichat/internal/models"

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

	// 初始化表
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
			mentions TEXT,
			session_id TEXT,
			FOREIGN KEY (role_id) REFERENCES ai_roles(id)
		)`,
		`CREATE TABLE IF NOT EXISTS chat_sessions (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			created_at DATETIME NOT NULL
		)`,
	}

	for _, q := range queries {
		if _, err := db.Exec(q); err != nil {
			return fmt.Errorf("failed to execute query: %w", err)
		}
	}

	return nil
}

// SaveAIRole 保存 AI 角色
func (s *Store) SaveAIRole(role *models.AIRole) error {
	query := `INSERT OR REPLACE INTO ai_roles 
		(id, name, avatar, description, provider, model, api_key, base_url, system_prompt, color, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := s.db.Exec(query,
		role.ID, role.Name, role.Avatar, role.Description,
		role.Provider, role.Model, role.APIKey, role.BaseURL,
		role.SystemPrompt, role.Color, role.CreatedAt, role.UpdatedAt,
	)
	return err
}

// GetAIRoles 获取所有 AI 角色
func (s *Store) GetAIRoles() ([]*models.AIRole, error) {
	query := `SELECT id, name, avatar, description, provider, model, api_key, base_url, system_prompt, color, created_at, updated_at 
		FROM ai_roles`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []*models.AIRole
	for rows.Next() {
		var role models.AIRole
		err := rows.Scan(
			&role.ID, &role.Name, &role.Avatar, &role.Description,
			&role.Provider, &role.Model, &role.APIKey, &role.BaseURL,
			&role.SystemPrompt, &role.Color, &role.CreatedAt, &role.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		roles = append(roles, &role)
	}

	return roles, nil
}

// SaveMessage 保存聊天消息
func (s *Store) SaveMessage(msg *models.ChatMessage) error {
	query := `INSERT INTO chat_messages (id, role_id, content, timestamp, mentions) VALUES (?, ?, ?, ?, ?)`
	_, err := s.db.Exec(query, msg.ID, msg.RoleID, msg.Content, msg.Timestamp, "")
	return err
}

// GetMessages 获取聊天消息
func (s *Store) GetMessages(limit int) ([]*models.ChatMessage, error) {
	query := `SELECT id, role_id, content, timestamp FROM chat_messages ORDER BY timestamp DESC LIMIT ?`

	rows, err := s.db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []*models.ChatMessage
	for rows.Next() {
		var msg models.ChatMessage
		err := rows.Scan(&msg.ID, &msg.RoleID, &msg.Content, &msg.Timestamp)
		if err != nil {
			return nil, err
		}
		messages = append(messages, &msg)
	}

	// 反转顺序（最新的在最后）
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, nil
}

// Close 关闭数据库连接
func (s *Store) Close() error {
	return s.db.Close()
}

// GenerateID 生成唯一 ID
func GenerateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
