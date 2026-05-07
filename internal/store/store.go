package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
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
			skill_ids TEXT DEFAULT '[]',
			is_agent INTEGER DEFAULT 0,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS sessions (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			role_ids TEXT,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS chat_messages (
			id TEXT PRIMARY KEY,
			session_id TEXT NOT NULL,
			role_id TEXT,
			content TEXT NOT NULL,
			timestamp DATETIME NOT NULL,
			mentions TEXT,
			FOREIGN KEY (session_id) REFERENCES sessions(id),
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
	if role.CreatedAt.IsZero() {
		role.CreatedAt = now
	}
	role.UpdatedAt = now

	query := `INSERT OR REPLACE INTO ai_roles
		(id, name, avatar, description, provider, model, api_key, base_url, system_prompt, color, skill_ids, is_agent, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	skillIDsJSON, _ := json.Marshal(role.SkillIDs)
	isAgent := 0
	if role.IsAgent {
		isAgent = 1
	}

	_, err := s.db.Exec(query,
		role.ID, role.Name, role.Avatar, role.Description,
		role.Provider, role.Model, role.APIKey, role.BaseURL,
		role.SystemPrompt, role.Color, string(skillIDsJSON), isAgent, role.CreatedAt, role.UpdatedAt,
	)
	return err
}

func (s *Store) DeleteAIRole(id string) error {
	_, err := s.db.Exec("DELETE FROM ai_roles WHERE id = ?", id)
	return err
}

func (s *Store) GetAIRoles() ([]*models.AIRole, error) {
	rows, err := s.db.Query(`SELECT id, name, avatar, description, provider, model, api_key, base_url, system_prompt, color, skill_ids, is_agent, created_at, updated_at FROM ai_roles`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []*models.AIRole
	for rows.Next() {
		var r models.AIRole
		var skillIDsJSON sql.NullString
		var isAgent int
		if err := rows.Scan(&r.ID, &r.Name, &r.Avatar, &r.Description, &r.Provider, &r.Model, &r.APIKey, &r.BaseURL, &r.SystemPrompt, &r.Color, &skillIDsJSON, &isAgent, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		if skillIDsJSON.Valid {
			json.Unmarshal([]byte(skillIDsJSON.String), &r.SkillIDs)
		}
		r.IsAgent = isAgent == 1
		roles = append(roles, &r)
	}
	return roles, nil
}

// ====== 会话 ======

func (s *Store) CreateSession(session *models.ChatSession) error {
	now := time.Now()
	if session.CreatedAt.IsZero() {
		session.CreatedAt = now
	}
	session.UpdatedAt = now

	roleIDsJSON, _ := json.Marshal(session.RoleIDs)

	query := `INSERT INTO sessions (id, name, role_ids, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`
	_, err := s.db.Exec(query, session.ID, session.Name, string(roleIDsJSON), session.CreatedAt, session.UpdatedAt)
	return err
}

func (s *Store) UpdateSession(session *models.ChatSession) error {
	session.UpdatedAt = time.Now()
	roleIDsJSON, _ := json.Marshal(session.RoleIDs)

	query := `UPDATE sessions SET name = ?, role_ids = ?, updated_at = ? WHERE id = ?`
	_, err := s.db.Exec(query, session.Name, string(roleIDsJSON), session.UpdatedAt, session.ID)
	return err
}

func (s *Store) DeleteSession(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM chat_messages WHERE session_id = ?", id); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM sessions WHERE id = ?", id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) GetSessions() ([]*models.ChatSession, error) {
	rows, err := s.db.Query(`SELECT id, name, role_ids, created_at, updated_at FROM sessions ORDER BY updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []*models.ChatSession
	for rows.Next() {
		var sess models.ChatSession
		var roleIDsJSON sql.NullString
		if err := rows.Scan(&sess.ID, &sess.Name, &roleIDsJSON, &sess.CreatedAt, &sess.UpdatedAt); err != nil {
			return nil, err
		}
		if roleIDsJSON.Valid {
			json.Unmarshal([]byte(roleIDsJSON.String), &sess.RoleIDs)
		}
		sessions = append(sessions, &sess)
	}

	// 填充消息数
	for _, sess := range sessions {
		var count int
		s.db.QueryRow("SELECT COUNT(*) FROM chat_messages WHERE session_id = ?", sess.ID).Scan(&count)
		sess.MessageCount = count
	}

	return sessions, nil
}

// ====== 消息 ======

func (s *Store) SaveMessage(msg *models.ChatMessage) error {
	mentionsJSON := ""
	if len(msg.Mentions) > 0 {
		data, _ := json.Marshal(msg.Mentions)
		mentionsJSON = string(data)
	}

	query := `INSERT OR REPLACE INTO chat_messages (id, session_id, role_id, content, timestamp, mentions) VALUES (?, ?, ?, ?, ?, ?)`
	_, err := s.db.Exec(query, msg.ID, msg.SessionID, msg.RoleID, msg.Content, msg.Timestamp, mentionsJSON)
	return err
}

func (s *Store) GetMessagesBySession(sessionID string, limit int) ([]models.ChatMessage, error) {
	query := `SELECT id, session_id, role_id, content, timestamp, mentions FROM chat_messages WHERE session_id = ? ORDER BY timestamp ASC LIMIT ?`

	rows, err := s.db.Query(query, sessionID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []models.ChatMessage
	for rows.Next() {
		var msg models.ChatMessage
		var mentionsJSON sql.NullString
		if err := rows.Scan(&msg.ID, &msg.SessionID, &msg.RoleID, &msg.Content, &msg.Timestamp, &mentionsJSON); err != nil {
			return nil, err
		}
		if mentionsJSON.Valid {
			json.Unmarshal([]byte(mentionsJSON.String), &msg.Mentions)
		}
		messages = append(messages, msg)
	}
	return messages, nil
}

func (s *Store) ClearSessionMessages(sessionID string) error {
	_, err := s.db.Exec("DELETE FROM chat_messages WHERE session_id = ?", sessionID)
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

func FormatMentions(mentions []string) string {
	if len(mentions) == 0 {
		return ""
	}
	return "@" + strings.Join(mentions, " @")
}
