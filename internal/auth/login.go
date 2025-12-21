// Package auth provides LinkedIn authentication functionality.
package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/go-rod/rod"
	"github.com/pankajraikar/autopilot/internal/stealth"
)

// LoginManager handles LinkedIn login operations.
type LoginManager struct {
	engine *stealth.Engine
}

// NewLoginManager creates a new login manager.
func NewLoginManager(engine *stealth.Engine) *LoginManager {
	return &LoginManager{
		engine: engine,
	}
}

// Login performs LinkedIn login with credentials.
func (l *LoginManager) Login(page *rod.Page, email, password string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	page = page.Context(ctx)

	// Navigate to LinkedIn login
	if err := page.Navigate("https://www.linkedin.com/login"); err != nil {
		return fmt.Errorf("failed to navigate to login: %w", err)
	}

	if err := page.WaitLoad(); err != nil {
		return fmt.Errorf("failed to wait for page load: %w", err)
	}

	// Find and fill email field
	emailField, err := page.Element("#username")
	if err != nil {
		return fmt.Errorf("failed to find email field: %w", err)
	}

	// Click and type email with human-like behavior
	if err := emailField.Click("left", 1); err != nil {
		return fmt.Errorf("failed to click email field: %w", err)
	}

	if err := l.engine.SimpleRandomDelay(ctx, 500, 1000); err != nil {
		return fmt.Errorf("delay interrupted: %w", err)
	}

	if err := l.engine.TypeText(ctx, page, email); err != nil {
		return fmt.Errorf("failed to type email: %w", err)
	}

	// Find and fill password field
	passwordField, err := page.Element("#password")
	if err != nil {
		return fmt.Errorf("failed to find password field: %w", err)
	}

	if err := passwordField.Click("left", 1); err != nil {
		return fmt.Errorf("failed to click password field: %w", err)
	}
	l.engine.SimpleRandomDelay(ctx, 500, 1000)

	if err := l.engine.TypeText(ctx, page, password); err != nil {
		return fmt.Errorf("failed to type password: %w", err)
	}

	// Click login button
	l.engine.SimpleRandomDelay(ctx, 1000, 2000)
	loginBtn, err := page.Element("button[type='submit']")
	if err != nil {
		return fmt.Errorf("failed to find login button: %w", err)
	}

	if err := loginBtn.Click("left", 1); err != nil {
		return fmt.Errorf("failed to click login button: %w", err)
	}

	select {
	case <-time.After(3 * time.Second):
	case <-ctx.Done():
		return fmt.Errorf("login timeout: %w", ctx.Err())
	}

	loggedIn, err := l.IsLoggedIn(page)
	if err != nil {
		return fmt.Errorf("login verification failed: %w", err)
	}
	if !loggedIn {
		return fmt.Errorf("login verification failed: not logged in after submission")
	}

	return nil
}

// IsLoggedIn checks if user is currently logged in.
func (l *LoginManager) IsLoggedIn(page *rod.Page) (bool, error) {
	// Check if we're on LinkedIn domain first
	info, err := page.Info()
	if err != nil {
		return false, err
	}
	url := info.URL
	if url == "" || url == "about:blank" {
		return false, nil
	}

	// Check for multiple possible indicators of being logged in
	// Try feed identity module (main feed)
	if _, err := page.Timeout(3 * time.Second).Element(".feed-identity-module"); err == nil {
		return true, nil
	}

	// Try global nav (appears on all logged-in pages)
	if _, err := page.Timeout(3 * time.Second).Element(".global-nav"); err == nil {
		return true, nil
	}

	// Try nav element (another indicator)
	if _, err := page.Timeout(3 * time.Second).Element("nav.global-nav__nav"); err == nil {
		return true, nil
	}

	// Check if we can see to user menu
	if _, err := page.Timeout(3 * time.Second).Element("#global-nav-icon"); err == nil {
		return true, nil
	}

	// If none found, not logged in
	return false, nil
}
