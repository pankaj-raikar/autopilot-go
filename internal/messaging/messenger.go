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
// Per DOM docs: Navigate to messaging thread and use div[role="textbox"] for input
func (m *Messenger) SendMessage(page *rod.Page, profile storage.Profile, message string) error {
	ctx := context.Background()

	profileID := profile.ProfileID
	if profileID == "" {
		profileID = profile.LinkedInID
	}

	// Navigate to messaging - try direct thread if we have one, otherwise compose new
	// The messaging URL pattern from documentation
	msgURL := fmt.Sprintf("https://www.linkedin.com/messaging/thread/new/?recipient=%s", profileID)

	m.engine.SimpleRandomDelay(ctx, 500, 1000)

	if err := page.Navigate(msgURL); err != nil {
		return fmt.Errorf("failed to navigate to messaging: %w", err)
	}

	// Wait for page load and messaging interface
	if err := page.Timeout(10 * time.Second).WaitLoad(); err != nil {
		return fmt.Errorf("messaging page did not load: %w", err)
	}
	time.Sleep(2 * time.Second)

	// Find message input using documented selectors
	msgInput, err := m.findMessageInput(page)
	if err != nil {
		return fmt.Errorf("failed to find message input: %w", err)
	}

	// Focus on input by clicking
	if err := msgInput.Click("left", 1); err != nil {
		return fmt.Errorf("failed to click message input: %w", err)
	}

	m.engine.SimpleRandomDelay(ctx, 500, 1000)

	// Type message with human-like behavior
	if err := m.engine.TypeText(ctx, page, message); err != nil {
		// Fallback to direct input for contenteditable elements
		// For contenteditable divs, we need to set textContent
		if _, evalErr := msgInput.Eval(`(el, msg) => { el.textContent = msg; el.dispatchEvent(new Event('input', {bubbles: true})); }`, message); evalErr != nil {
			// Final fallback: try Input method
			if inputErr := msgInput.Input(message); inputErr != nil {
				return fmt.Errorf("failed to type message: %w", inputErr)
			}
		}
	}

	m.engine.SimpleRandomDelay(ctx, 1000, 2000)

	// Click send button
	if err := m.clickSendButton(ctx, page); err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	// Wait for message to be sent
	time.Sleep(1 * time.Second)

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
// Per DOM docs (messaging-deep-dive.md):
// - Primary: div[role="textbox"]
// - Fallback: contenteditable elements
func (m *Messenger) findMessageInput(page *rod.Page) (*rod.Element, error) {
	// Selectors ordered by reliability per documentation
	selectors := []string{
		"div[role='textbox']",           // Primary - from DOM docs
		"div[contenteditable='true']",   // Fallback - contenteditable
		"div.msg-form__contenteditable", // Legacy selector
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
// Per DOM docs (messaging-deep-dive.md):
// - Primary: button[aria-label*="Send"]
// - Fallback: button with send-related class
func (m *Messenger) clickSendButton(ctx context.Context, page *rod.Page) error {
	// Selectors ordered by reliability per documentation
	selectors := []string{
		"button[aria-label*='Send']",         // Primary - from DOM docs
		"button[data-test-id='send-button']", // From messaging-deep-dive.md
		"button.msg-form__send-button",       // Legacy selector
		"button[type='submit']",              // Generic fallback
	}

	for _, sel := range selectors {
		btn, err := page.Timeout(3 * time.Second).Element(sel)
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
