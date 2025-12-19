// Package auth provides session management.
package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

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
	if err := validateSessionName(name); err != nil {
		return fmt.Errorf("invalid session name: %w", err)
	}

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
	if err := validateSessionName(name); err != nil {
		return fmt.Errorf("invalid session name: %w", err)
	}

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
	params := make([]*proto.NetworkCookieParam, len(cookies))
	for i, cookie := range cookies {
		params[i] = &proto.NetworkCookieParam{
			Name:     cookie.Name,
			Value:    cookie.Value,
			Domain:   cookie.Domain,
			Path:     cookie.Path,
			Secure:   cookie.Secure,
			HTTPOnly: cookie.HTTPOnly,
			Expires:  cookie.Expires,
			SameSite: cookie.SameSite,
			Priority: cookie.Priority,
		}
	}

	if err := page.SetCookies(params); err != nil {
		return fmt.Errorf("failed to set cookies: %w", err)
	}

	return nil
}

// validateSessionName validates the session name to prevent path traversal attacks.
// Accepts only alphanumeric characters, underscores, and hyphens.
func validateSessionName(name string) error {
	if name == "" {
		return fmt.Errorf("session name cannot be empty")
	}

	// Check for path separators and parent directory references
	if filepath.Base(name) != name {
		return fmt.Errorf("session name contains invalid path characters")
	}

	// Enforce safe naming: alphanumeric, underscore, hyphen only
	matched, err := regexp.MatchString(`^[A-Za-z0-9_-]+$`, name)
	if err != nil {
		return fmt.Errorf("name validation regex error: %w", err)
	}
	if !matched {
		return fmt.Errorf("session name must contain only alphanumeric characters, underscores, and hyphens")
	}

	return nil
}

// SessionExists checks if a session file exists.
func (s *SessionManager) SessionExists(name string) bool {
	if err := validateSessionName(name); err != nil {
		return false
	}

	filePath := filepath.Join(s.sessionDir, name+".json")
	_, err := os.Stat(filePath)
	return !errors.Is(err, os.ErrNotExist)
}

// DeleteSession removes a session file.
func (s *SessionManager) DeleteSession(name string) error {
	if err := validateSessionName(name); err != nil {
		return fmt.Errorf("invalid session name: %w", err)
	}

	filePath := filepath.Join(s.sessionDir, name+".json")
	if err := os.Remove(filePath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("failed to delete session file: %w", err)
	}
	return nil
}
