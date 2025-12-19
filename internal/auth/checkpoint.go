// Package auth provides checkpoint detection.
package auth

import (
	"fmt"
	"strings"
	"time"

	"github.com/go-rod/rod"
)

// CheckpointDetector detects LinkedIn security checkpoints.
type CheckpointDetector struct{}

// NewCheckpointDetector creates a new checkpoint detector.
func NewCheckpointDetector() *CheckpointDetector {
	return &CheckpointDetector{}
}

// CheckpointType represents the type of security checkpoint.
type CheckpointType string

const (
	CheckpointNone    CheckpointType = "none"
	CheckpointCaptcha CheckpointType = "captcha"
	CheckpointPhone   CheckpointType = "phone"
	CheckpointEmail   CheckpointType = "email"
	CheckpointBlocked CheckpointType = "blocked"
	CheckpointUnknown CheckpointType = "unknown"
)

// DetectCheckpoint checks for security checkpoints on the page.
func (c *CheckpointDetector) DetectCheckpoint(page *rod.Page) (CheckpointType, error) {
	info, err := page.Info()
	if err != nil {
		return CheckpointNone, fmt.Errorf("failed to get page info: %w", err)
	}
	url := info.URL

	// Check URL patterns
	if containsAny(url, []string{"checkpoint", "challenge"}) {
		return c.identifyCheckpointType(page), nil
	}

	// Check for captcha elements
	if c.hasCaptcha(page) {
		return CheckpointCaptcha, nil
	}

	// Check for verification elements
	if c.hasPhoneVerification(page) {
		return CheckpointPhone, nil
	}

	if c.hasEmailVerification(page) {
		return CheckpointEmail, nil
	}

	// Check for blocked message
	if c.isBlocked(page) {
		return CheckpointBlocked, nil
	}

	return CheckpointNone, nil
}

// identifyCheckpointType identifies the specific checkpoint type.
func (c *CheckpointDetector) identifyCheckpointType(page *rod.Page) CheckpointType {
	if c.hasCaptcha(page) {
		return CheckpointCaptcha
	}
	if c.hasPhoneVerification(page) {
		return CheckpointPhone
	}
	if c.hasEmailVerification(page) {
		return CheckpointEmail
	}
	return CheckpointUnknown
}

// hasCaptcha checks for captcha elements.
func (c *CheckpointDetector) hasCaptcha(page *rod.Page) bool {
	selectors := []string{
		"iframe[src*='captcha']",
		"iframe[src*='recaptcha']",
		".captcha",
		"#captcha",
	}
	return c.hasAnyElement(page, selectors)
}

// hasPhoneVerification checks for phone verification.
func (c *CheckpointDetector) hasPhoneVerification(page *rod.Page) bool {
	selectors := []string{
		"input[name*='phone']",
		"[data-test-id='phone-verification']",
	}
	return c.hasAnyElement(page, selectors)
}

// hasEmailVerification checks for email verification.
func (c *CheckpointDetector) hasEmailVerification(page *rod.Page) bool {
	selectors := []string{
		"input[name*='pin']",
		"[data-test-id='email-verification']",
	}
	return c.hasAnyElement(page, selectors)
}

// isBlocked checks if account is blocked.
func (c *CheckpointDetector) isBlocked(page *rod.Page) bool {
	selectors := []string{
		".restricted-account",
		"[data-test-id='account-restricted']",
	}
	return c.hasAnyElement(page, selectors)
}

// hasAnyElement checks if any of the selectors exist.
func (c *CheckpointDetector) hasAnyElement(page *rod.Page, selectors []string) bool {
	for _, sel := range selectors {
		_, err := page.Timeout(500 * time.Millisecond).Element(sel)
		if err == nil {
			return true
		}
	}
	return false
}

// WaitForManualResolution waits for user to resolve checkpoint.
func (c *CheckpointDetector) WaitForManualResolution(page *rod.Page, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		cpType, err := c.DetectCheckpoint(page)
		if err != nil {
			return fmt.Errorf("failed to detect checkpoint: %w", err)
		}
		if cpType == CheckpointNone {
			return nil
		}
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("checkpoint not resolved within timeout")
}

// containsAny checks if s contains any of the substrings.
func containsAny(s string, substrings []string) bool {
	for _, sub := range substrings {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
