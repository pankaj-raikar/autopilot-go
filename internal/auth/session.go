// Package auth provides session management.
package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// SessionManager handles browser session persistence.
type SessionManager struct {
	sessionDir string
}

// NewSessionManager creates a new session manager.
func NewSessionManager(sessionDir string) *SessionManager {
	return &SessionManager{
		sessionDir: sessionDir,
	}
}

// SaveSession saves browser cookies to file.
func (s *SessionManager) SaveSession(page *rod.Page, name string) error {
	cookies, err := page.Cookies(nil)
	if err != nil {
		return fmt.Errorf("failed to get cookies: %w", err)
	}

	if err := os.MkdirAll(s.sessionDir, 0755); err != nil {
		return fmt.Errorf("failed to create session dir: %w", err)
	}

	filePath := filepath.Join(s.sessionDir, name+".json")
	data, err := json.Marshal(cookies)
	if err != nil {
		return fmt.Errorf("failed to marshal cookies: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0600); err != nil {
		return fmt.Errorf("failed to write session file: %w", err)
	}

	return nil
}

// LoadSession loads browser cookies from file.
func (s *SessionManager) LoadSession(page *rod.Page, name string) error {
	filePath := filepath.Join(s.sessionDir, name+".json")
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read session file: %w", err)
	}

	var cookies []*proto.NetworkCookie
	if err := json.Unmarshal(data, &cookies); err != nil {
		return fmt.Errorf("failed to unmarshal cookies: %w", err)
	}

	// Convert to cookie params
	for _, cookie := range cookies {
		err := page.SetCookies([]*proto.NetworkCookieParam{
			{
				Name:     cookie.Name,
				Value:    cookie.Value,
				Domain:   cookie.Domain,
				Path:     cookie.Path,
				Secure:   cookie.Secure,
				HTTPOnly: cookie.HTTPOnly,
			},
		})
		if err != nil {
			return fmt.Errorf("failed to set cookie: %w", err)
		}
	}

	return nil
}

// SessionExists checks if a session file exists.
func (s *SessionManager) SessionExists(name string) bool {
	filePath := filepath.Join(s.sessionDir, name+".json")
	_, err := os.Stat(filePath)
	return err == nil
}

// DeleteSession removes a session file.
func (s *SessionManager) DeleteSession(name string) error {
	filePath := filepath.Join(s.sessionDir, name+".json")
	return os.Remove(filePath)
}
