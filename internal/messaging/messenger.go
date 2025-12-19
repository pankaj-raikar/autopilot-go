// Package messaging provides LinkedIn messaging functionality.
package messaging

import (
	"context"
	"fmt"
	"time"

	"github.com/go-rod/rod"
	"github.com/pankajraikar/autopilot/internal/stealth"
	"github.com/pankajraikar/autopilot/internal/storage"
)

// Messenger handles sending messages.
type Messenger struct {
	engine    *stealth.Engine
	storage   *storage.SQLiteStorage
	templates *TemplateManager
}

// NewMessenger creates a new messenger.
func NewMessenger(engine *stealth.Engine, store *storage.SQLiteStorage) *Messenger {
	return &Messenger{
		engine:    engine,
		storage:   store,
		templates: NewTemplateManager(),
	}
}

// SendMessage sends a message to a connection.
func (m *Messenger) SendMessage(page *rod.Page, profile storage.Profile, message string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	profileID := profile.ProfileID
	if profileID == "" {
		profileID = profile.LinkedInID
	}

	// Navigate to messaging
	msgURL := fmt.Sprintf("https://www.linkedin.com/messaging/thread/new/?recipient=%s", profileID)

	if err := page.Navigate(msgURL); err != nil {
		return fmt.Errorf("failed to navigate to messaging: %w", err)
	}

	// Wait for page load
	time.Sleep(3 * time.Second)

	// Find message input
	msgInput, err := m.findMessageInput(page)
	if err != nil {
		return fmt.Errorf("failed to find message input: %w", err)
	}

	// Click input
	if err := msgInput.Click("left", 1); err != nil {
		return fmt.Errorf("failed to click message input: %w", err)
	}

	m.engine.SimpleRandomDelay(ctx, 500, 1000)

	// Type message with human-like behavior
	if err := m.engine.TypeText(ctx, page, message); err != nil {
		// Fallback to direct input
		if err := msgInput.Input(message); err != nil {
			return fmt.Errorf("failed to type message: %w", err)
		}
	}

	m.engine.SimpleRandomDelay(ctx, 1000, 2000)

	// Click send button
	if err := m.clickSendButton(ctx, page); err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	// Record message
	msg := storage.Message{
		ProfileID: profileID,
		Direction: "outbound",
		Content:   message,
		IsInbound: false,
		SentAt:    time.Now(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := m.storage.CreateMessage(&msg); err != nil {
		// Message was sent successfully, but failed to persist to storage.
		// This is a data loss scenario that should be logged and handled carefully.
		return fmt.Errorf("message sent but failed to save to storage: %w", err)
	}

	return nil
}

// findMessageInput finds the message input field.
func (m *Messenger) findMessageInput(page *rod.Page) (*rod.Element, error) {
	selectors := []string{
		"div.msg-form__contenteditable",
		"div[role='textbox']",
		"div.msg-form__msg-content-container div[contenteditable='true']",
	}

	for _, sel := range selectors {
		elem, err := page.Timeout(5 * time.Second).Element(sel)
		if err == nil {
			return elem, nil
		}
	}

	return nil, fmt.Errorf("message input not found")
}

// clickSendButton clicks the send button.
func (m *Messenger) clickSendButton(ctx context.Context, page *rod.Page) error {
	selectors := []string{
		"button.msg-form__send-button",
		"button[type='submit']",
	}

	for _, sel := range selectors {
		btn, err := page.Timeout(2 * time.Second).Element(sel)
		if err == nil {
			m.engine.SimpleRandomDelay(ctx, 300, 600)
			return btn.Click("left", 1)
		}
	}

	return fmt.Errorf("send button not found")
}

// SendTemplatedMessage sends a message using a template.
func (m *Messenger) SendTemplatedMessage(page *rod.Page, profile storage.Profile, templateName string) error {
	message, err := m.templates.Render(templateName, map[string]string{
		"name":    profile.Name,
		"company": profile.Company,
		"title":   profile.Headline,
	})
	if err != nil {
		return fmt.Errorf("failed to render template: %w", err)
	}

	return m.SendMessage(page, profile, message)
}

// GetConversation retrieves conversation with a profile.
func (m *Messenger) GetConversation(profileID int64) ([]storage.Message, error) {
	return m.storage.GetMessagesByProfile(profileID)
}
