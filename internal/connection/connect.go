// Package connection provides connection request functionality.
package connection

import (
	"context"
	"fmt"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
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
func (c *Connector) SendConnectionRequest(page *rod.Page, profile storage.Profile, note string) error {
	ctx := context.Background()

	// Validate profile has an identifier
	profileID := profile.ProfileID
	if profileID == "" {
		profileID = profile.LinkedInID
	}
	if profileID == "" {
		return fmt.Errorf("profile has no valid identifier")
	}

	// Check rate limits
	if !c.limiter.TryAcquire() {
		return fmt.Errorf("rate limit exceeded")
	}

	// Navigate to profile
	profileURL := profile.LinkedInURL
	if profileURL == "" {
		profileURL = profile.URL
	}
	if err := page.Navigate(profileURL); err != nil {
		return fmt.Errorf("failed to navigate to profile: %w", err)
	}

	// Wait for page load
	time.Sleep(3 * time.Second)
	c.engine.SimulateScroll(ctx, page)

	// Find connect button
	connectBtn, err := c.findConnectButton(page)
	if err != nil {
		return fmt.Errorf("failed to find connect button: %w", err)
	}

	// Click connect button
	c.engine.SimpleRandomDelay(ctx, 500, 1000)
	if err := connectBtn.Click("left", 1); err != nil {
		return fmt.Errorf("failed to click connect button: %w", err)
	}

	// Wait for modal
	time.Sleep(1 * time.Second)

	// Add note if provided
	if note != "" {
		if err := c.addNote(ctx, page, note); err != nil {
			// Continue even if note fails
			fmt.Printf("Warning: failed to add note: %v\n", err)
		}
	}

	// Click send button
	if err := c.clickSendButton(page); err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}

	// Record the request (no-op since TryAcquire already records it)
	// c.limiter.RecordSend()

	request := storage.ConnectionRequest{
		ProfileID:   profileID,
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

// findConnectButton finds the connect button on a profile page.
func (c *Connector) findConnectButton(page *rod.Page) (*rod.Element, error) {
	// Try different selectors
	selectors := []string{
		"button[aria-label*='Connect']",
		"button.pvs-profile-actions__action",
	}

	for _, sel := range selectors {
		elem, err := page.Timeout(2 * time.Second).Element(sel)
		if err == nil {
			text, _ := elem.Text()
			if text == "Connect" || text == "connect" {
				return elem, nil
			}
		}
	}

	// Try More button first
	moreBtn, err := page.Timeout(2 * time.Second).Element("button[aria-label*='More actions']")
	if err == nil {
		if err := moreBtn.Click("left", 1); err == nil {
			time.Sleep(500 * time.Millisecond)
			// Look for Connect in dropdown
			connectItem, err := page.Timeout(2 * time.Second).Element("div[aria-label*='Connect']")
			if err == nil {
				return connectItem, nil
			}
			// Close dropdown by pressing Escape if Connect not found
			page.Keyboard.Press(input.Escape)
		}
	}

	return nil, fmt.Errorf("connect button not found")
}

// addNote adds a personalized note to the connection request.
func (c *Connector) addNote(ctx context.Context, page *rod.Page, note string) error {
	// Click "Add a note" button
	addNoteBtn, err := page.Timeout(2 * time.Second).Element("button[aria-label*='Add a note']")
	if err != nil {
		return fmt.Errorf("add note button not found: %w", err)
	}

	if err := addNoteBtn.Click("left", 1); err != nil {
		return fmt.Errorf("failed to click add note: %w", err)
	}

	time.Sleep(500 * time.Millisecond)

	// Find note textarea
	textarea, err := page.Element("textarea[name='message']")
	if err != nil {
		return fmt.Errorf("note textarea not found: %w", err)
	}

	// Focus the textarea
	if err := textarea.Click("left", 1); err != nil {
		return fmt.Errorf("failed to focus textarea: %w", err)
	}

	// Type note with human-like behavior
	c.engine.SimpleRandomDelay(ctx, 300, 600)
	if err := c.engine.TypeText(ctx, page, note); err != nil {
		// Fallback to direct input
		if err := textarea.Input(note); err != nil {
			return fmt.Errorf("failed to type note: %w", err)
		}
	}

	return nil
}

// clickSendButton clicks the send button.
func (c *Connector) clickSendButton(page *rod.Page) error {
	selectors := []string{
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
