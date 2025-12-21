// Package storage provides SQLite-based persistence.
package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// SQLiteStorage implements storage using SQLite.
type SQLiteStorage struct {
	db *sql.DB
}

// NewSQLiteStorage creates a new SQLite storage.
func NewSQLiteStorage(dbPath string) (*SQLiteStorage, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("creating directory: %w", err)
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("connecting: %w", err)
	}

	s := &SQLiteStorage{db: db}
	if err := s.createTables(); err != nil {
		db.Close()
		return nil, fmt.Errorf("creating tables: %w", err)
	}

	return s, nil
}

func (s *SQLiteStorage) createTables() error {
	schema := `
	CREATE TABLE IF NOT EXISTS profiles (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		url TEXT UNIQUE NOT NULL,
		linkedin_id TEXT,
		name TEXT,
		headline TEXT,
		company TEXT,
		location TEXT,
		connection_sent BOOLEAN DEFAULT FALSE,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS connection_requests (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		profile_id INTEGER NOT NULL,
		status TEXT DEFAULT 'pending',
		has_note BOOLEAN DEFAULT FALSE,
		note_content TEXT,
		sent_at DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		profile_id INTEGER NOT NULL,
		content TEXT,
		is_inbound BOOLEAN DEFAULT FALSE,
		sent_at DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`
	_, err := s.db.Exec(schema)
	return err
}

// Close closes the database.
func (s *SQLiteStorage) Close() error {
	return s.db.Close()
}

// SaveProfile saves a profile.
func (s *SQLiteStorage) SaveProfile(p *Profile) error {
	query := `INSERT INTO profiles (url, linkedin_id, name, headline, company, location, connection_sent, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(url) DO UPDATE SET 
			linkedin_id=excluded.linkedin_id,
			name=excluded.name, 
			headline=excluded.headline, 
			company=excluded.company, 
			location=excluded.location`
	result, err := s.db.Exec(query, p.URL, p.LinkedInID, p.Name, p.Headline, p.Company, p.Location, p.ConnectionSent, time.Now())
	if err != nil {
		return err
	}
	if p.ID == 0 {
		id, err := result.LastInsertId()
		if err != nil {
			return fmt.Errorf("getting last insert Id: %w", err)
		}
		p.ID = id
	}
	return nil
}

// UpdateProfile updates a profile.
func (s *SQLiteStorage) UpdateProfile(p *Profile) error {
	_, err := s.db.Exec("UPDATE profiles SET connection_sent=? WHERE id=?", p.ConnectionSent, p.ID)
	return err
}

// GetProfile gets a profile by ID.
func (s *SQLiteStorage) GetProfile(id int64) (*Profile, error) {
	p := &Profile{}
	err := s.db.QueryRow("SELECT id, url, linkedin_id, name, headline, company, location, connection_sent FROM profiles WHERE id=?", id).
		Scan(&p.ID, &p.URL, &p.LinkedInID, &p.Name, &p.Headline, &p.Company, &p.Location, &p.ConnectionSent)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

// ProfileExists checks if a profile exists.
func (s *SQLiteStorage) ProfileExists(url string) (bool, error) {
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM profiles WHERE url=?", url).Scan(&count)
	return count > 0, err
}

// GetProfileCount returns total profiles.
func (s *SQLiteStorage) GetProfileCount() (int, error) {
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM profiles").Scan(&count)
	return count, err
}

// GetPendingProfiles gets profiles without connection requests.
func (s *SQLiteStorage) GetPendingProfiles(limit int) ([]*Profile, error) {
	rows, err := s.db.Query(`SELECT id, url, linkedin_id, name, headline, company, location FROM profiles 
		WHERE connection_sent=FALSE ORDER BY created_at LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var profiles []*Profile
	for rows.Next() {
		p := &Profile{}
		if err := rows.Scan(&p.ID, &p.URL, &p.LinkedInID, &p.Name, &p.Headline, &p.Company, &p.Location); err != nil {
			return nil, err
		}
		profiles = append(profiles, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return profiles, nil
}

// SaveConnectionRequest saves a connection request.
func (s *SQLiteStorage) SaveConnectionRequest(r *ConnectionRequest) error {
	result, err := s.db.Exec("INSERT INTO connection_requests (profile_id, status, has_note, note_content, sent_at, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		r.ProfileID, r.Status, r.HasNote, r.NoteContent, r.SentAt, time.Now())
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	r.ID = id
	return nil
}

// GetTodayConnectionCount returns connections sent today.
func (s *SQLiteStorage) GetTodayConnectionCount() (int, error) {
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM connection_requests WHERE date(sent_at)=date('now')").Scan(&count)
	return count, err
}

// GetWeeklyConnectionCount returns connections sent this week.
func (s *SQLiteStorage) GetWeeklyConnectionCount() (int, error) {
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM connection_requests WHERE sent_at >= date('now', '-7 days')").Scan(&count)
	return count, err
}

// SaveMessage saves a message.

func (s *SQLiteStorage) SaveMessage(m *Message) error {
	result, err := s.db.Exec("INSERT INTO messages (profile_id, content, is_inbound, sent_at, created_at) VALUES (?, ?, ?, ?, ?)",
		m.ProfileID, m.Content, m.IsInbound, m.SentAt, time.Now())
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	m.ID = id
	return nil
}

// GetTodayMessageCount returns messages sent today.
func (s *SQLiteStorage) GetTodayMessageCount() (int, error) {
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM messages WHERE date(sent_at)=date('now') AND is_inbound=FALSE").Scan(&count)
	return count, err
}

// GetProfiles returns profiles with limit.
func (s *SQLiteStorage) GetProfiles(limit int) ([]Profile, error) {
	rows, err := s.db.Query(`SELECT id, url, linkedin_id, name, headline, company, location, connection_sent FROM profiles LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var profiles []Profile
	for rows.Next() {
		p := Profile{}
		if err := rows.Scan(&p.ID, &p.URL, &p.LinkedInID, &p.Name, &p.Headline, &p.Company, &p.Location, &p.ConnectionSent); err != nil {
			return nil, err
		}
		profiles = append(profiles, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return profiles, nil
}

// CreateConnectionRequest creates a connection request.
func (s *SQLiteStorage) CreateConnectionRequest(r *ConnectionRequest) error {
	return s.SaveConnectionRequest(r)
}

// GetConnectionRequest gets a connection request by profile ID.
func (s *SQLiteStorage) GetConnectionRequest(profileID string) (*ConnectionRequest, error) {
	r := &ConnectionRequest{}
	err := s.db.QueryRow("SELECT id, profile_id, status, has_note, note_content, sent_at FROM connection_requests WHERE profile_id=?", profileID).
		Scan(&r.ID, &r.ProfileID, &r.Status, &r.HasNote, &r.NoteContent, &r.SentAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("connection request not found")
	}
	return r, err
}

// UpdateConnectionRequest updates a connection request.
func (s *SQLiteStorage) UpdateConnectionRequest(r *ConnectionRequest) error {
	_, err := s.db.Exec("UPDATE connection_requests SET status=? WHERE id=?", r.Status, r.ID)
	return err
}

// GetConnectionRequestsByStatus returns connection requests by status.
func (s *SQLiteStorage) GetConnectionRequestsByStatus(status string) ([]ConnectionRequest, error) {
	rows, err := s.db.Query("SELECT id, profile_id, status, has_note, note_content, sent_at FROM connection_requests WHERE status=?", status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var requests []ConnectionRequest
	for rows.Next() {
		r := ConnectionRequest{}
		if err := rows.Scan(&r.ID, &r.ProfileID, &r.Status, &r.HasNote, &r.NoteContent, &r.SentAt); err != nil {
			return nil, err
		}
		requests = append(requests, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return requests, nil
}

// CreateMessage creates a message.
func (s *SQLiteStorage) CreateMessage(m *Message) error {
	return s.SaveMessage(m)
}

// GetMessagesByProfile returns messages for a profile.
func (s *SQLiteStorage) GetMessagesByProfile(profileID int64) ([]Message, error) {
	rows, err := s.db.Query("SELECT id, profile_id, content, is_inbound, sent_at FROM messages WHERE profile_id=? ORDER BY sent_at", profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		m := Message{}
		if err := rows.Scan(&m.ID, &m.ProfileID, &m.Content, &m.IsInbound, &m.SentAt); err != nil {
			return nil, err
		}
		messages = append(messages, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return messages, nil
}

// GetRecentMessages returns recent messages.
func (s *SQLiteStorage) GetRecentMessages(limit int) ([]Message, error) {
	rows, err := s.db.Query("SELECT id, profile_id, content, is_inbound, sent_at FROM messages ORDER BY sent_at DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		m := Message{}
		if err := rows.Scan(&m.ID, &m.ProfileID, &m.Content, &m.IsInbound, &m.SentAt); err != nil {
			return nil, err
		}
		messages = append(messages, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return messages, nil
}

// GetMessagesByDirection returns messages by direction.
func (s *SQLiteStorage) GetMessagesByDirection(direction string) ([]Message, error) {
	isInbound := direction == "inbound"
	rows, err := s.db.Query("SELECT id, profile_id, content, is_inbound, sent_at FROM messages WHERE is_inbound=? ORDER BY sent_at", isInbound)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		m := Message{}
		if err := rows.Scan(&m.ID, &m.ProfileID, &m.Content, &m.IsInbound, &m.SentAt); err != nil {
			return nil, err
		}
		messages = append(messages, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return messages, nil
}
