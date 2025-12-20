// Package connection provides connection request functionality.
package connection

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/pankajraikar/autopilot/internal/stealth"
	"github.com/pankajraikar/autopilot/internal/storage"
)

// Connector handles sending connection requests.
type Connector struct {
	engine  *stealth.Engine
	storage *storage.SQLiteStorage
	tracker *Tracker
	limiter *RateLimiter
}

// NewConnector creates a new connector.
func NewConnector(engine *stealth.Engine, store *storage.SQLiteStorage) *Connector {
	return &Connector{
		engine:  engine,
		storage: store,
		tracker: NewTracker(store),
		limiter: NewRateLimiter(20, 100), // 20/hour, 100/day
	}
}

// SendConnectionRequest sends a connection request to a profile.
// Uses the documented preload URL approach per linkedin-dom-structure.md:
// URL pattern: /preload/search-custom-invite/?vanityName={username}
func (c *Connector) SendConnectionRequest(page *rod.Page, profile storage.Profile, note string) error {
	ctx := context.Background()

	// Extract vanity name (profile ID) from profile
	vanityName := profile.ProfileID
	if vanityName == "" {
		vanityName = profile.LinkedInID
	}
	if vanityName == "" {
		// Try to extract from URL
		vanityName = c.extractVanityName(profile.LinkedInURL)
	}
	if vanityName == "" {
		vanityName = c.extractVanityName(profile.URL)
	}
	if vanityName == "" {
		return fmt.Errorf("profile has no valid vanity name/identifier")
	}

	// Check rate limits
	if !c.limiter.TryAcquire() {
		return fmt.Errorf("rate limit exceeded")
	}

	// Navigate directly to the connection invite URL (documented approach)
	// This is more reliable than finding connect button on profile page
	connectURL := fmt.Sprintf("https://www.linkedin.com/preload/search-custom-invite/?vanityName=%s", vanityName)

	c.engine.SimpleRandomDelay(ctx, 1000, 2000)

	if err := page.Navigate(connectURL); err != nil {
		return fmt.Errorf("failed to navigate to connect URL: %w", err)
	}

	// Wait for modal to appear
	// Per DOM docs: Modal container is div[role="dialog"] or div[id="artdeco-modal-outlet"]
	time.Sleep(2 * time.Second)

	modal, err := c.waitForConnectionModal(page)
	if err != nil {
		return fmt.Errorf("connection modal did not appear: %w", err)
	}

	// Add note if provided
	if note != "" {
		if err := c.addNote(ctx, page, modal, note); err != nil {
			// Log warning but continue - we can still send without note
			fmt.Printf("Warning: failed to add note: %v, continuing without note\n", err)
		}
	} else {
		// Click "Send without a note" button
		if err := c.clickSendWithoutNote(page, modal); err != nil {
			return fmt.Errorf("failed to send request: %w", err)
		}
	}

	// Wait for confirmation
	time.Sleep(1 * time.Second)

	// Record the request
	request := storage.ConnectionRequest{
		ProfileID:   vanityName,
		Status:      "pending",
		HasNote:     note != "",
		NoteContent: note,
		SentAt:      time.Now(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := c.storage.CreateConnectionRequest(&request); err != nil {
		fmt.Printf("Warning: failed to save request: %v\n", err)
	}

	return nil
}

// extractVanityName extracts the vanity name from a LinkedIn profile URL.
// URL format: https://www.linkedin.com/in/{vanity-name}/...
func (c *Connector) extractVanityName(url string) string {
	if url == "" {
		return ""
	}
	// Remove trailing slashes and query params
	url = strings.Split(url, "?")[0]
	url = strings.TrimSuffix(url, "/")

	// Extract /in/{name} part
	if idx := strings.Index(url, "/in/"); idx != -1 {
		remaining := url[idx+4:] // after "/in/"
		// Get just the vanity name (before any additional path)
		parts := strings.Split(remaining, "/")
		if len(parts) > 0 && parts[0] != "" {
			return parts[0]
		}
	}
	return ""
}

// waitForConnectionModal waits for the connection modal to appear.
func (c *Connector) waitForConnectionModal(page *rod.Page) (*rod.Element, error) {
	// Per DOM docs: Modal selectors
	selectors := []string{
		"div[role='dialog']",
		"div[id='artdeco-modal-outlet']",
		".artdeco-modal",
	}

	for _, sel := range selectors {
		modal, err := page.Timeout(5 * time.Second).Element(sel)
		if err == nil {
			return modal, nil
		}
	}

	return nil, fmt.Errorf("connection modal not found")
}

// addNote adds a personalized note to the connection request.
// Per DOM docs: "Add a note" button and textarea in modal
func (c *Connector) addNote(ctx context.Context, page *rod.Page, modal *rod.Element, note string) error {
	// Click "Add a note" button
	// Per DOM docs: button:has-text("Add a note")
	addNoteSelectors := []string{
		"button:has-text('Add a note')",
		"button[aria-label*='Add a note']",
	}

	var addNoteBtn *rod.Element
	var err error
	for _, sel := range addNoteSelectors {
		addNoteBtn, err = page.Timeout(3 * time.Second).Element(sel)
		if err == nil {
			break
		}
	}

	if addNoteBtn == nil {
		return fmt.Errorf("add note button not found")
	}

	if err := addNoteBtn.Click("left", 1); err != nil {
		return fmt.Errorf("failed to click add note: %w", err)
	}

	time.Sleep(500 * time.Millisecond)

	// Find note textarea
	// Per DOM docs: textarea[placeholder*="note"] or just textarea in modal
	textareaSelectors := []string{
		"textarea[placeholder*='note']",
		"textarea[name='message']",
		"textarea",
	}

	var textarea *rod.Element
	for _, sel := range textareaSelectors {
		textarea, err = page.Timeout(3 * time.Second).Element(sel)
		if err == nil {
			break
		}
	}

	if textarea == nil {
		return fmt.Errorf("note textarea not found")
	}

	// Clear and type note
	if err := textarea.Click("left", 1); err != nil {
		return fmt.Errorf("failed to focus textarea: %w", err)
	}

	// Clear existing content first
	textarea.SelectAllText()
	time.Sleep(100 * time.Millisecond)

	// Type note with human-like behavior
	c.engine.SimpleRandomDelay(ctx, 300, 600)
	if err := c.engine.TypeText(ctx, page, note); err != nil {
		// Fallback to direct input
		if err := textarea.Input(note); err != nil {
			return fmt.Errorf("failed to type note: %w", err)
		}
	}

	time.Sleep(300 * time.Millisecond)

	// Click Send button after adding note
	return c.clickSendButton(page)
}

// clickSendWithoutNote clicks the "Send without a note" button.
// Per DOM docs: button:has-text("Send without a note")
func (c *Connector) clickSendWithoutNote(page *rod.Page, modal *rod.Element) error {
	selectors := []string{
		"button:has-text('Send without a note')",
		"button:has-text('Send')",
		"button[aria-label*='Send']",
	}

	for _, sel := range selectors {
		btn, err := page.Timeout(3 * time.Second).Element(sel)
		if err == nil {
			ctx := context.Background()
			c.engine.SimpleRandomDelay(ctx, 500, 1000)
			return btn.Click("left", 1)
		}
	}

	return fmt.Errorf("send button not found")
}

// clickSendButton clicks the send button.
func (c *Connector) clickSendButton(page *rod.Page) error {
	selectors := []string{
		"button:has-text('Send')",
		"button[aria-label*='Send']",
	}

	for _, sel := range selectors {
		btn, err := page.Timeout(2 * time.Second).Element(sel)
		if err == nil {
			ctx := context.Background()
			c.engine.SimpleRandomDelay(ctx, 500, 1000)
			return btn.Click("left", 1)
		}
	}

	return fmt.Errorf("send button not found")
}
