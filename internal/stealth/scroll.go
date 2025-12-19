// Package stealth provides scroll simulation.
package stealth

import (
	"context"
	"math/rand"
	"time"

	"github.com/go-rod/rod"
	"github.com/pankajraikar/autopilot/config"
)

// ScrollSimulator simulates human-like scrolling.
type ScrollSimulator struct {
	config *config.StealthConfig
}

// NewScrollSimulator creates a new scroll simulator.
func NewScrollSimulator(cfg *config.StealthConfig) *ScrollSimulator {
	return &ScrollSimulator{config: cfg}
}

// Scroll scrolls the page by the given amount.
func (s *ScrollSimulator) Scroll(ctx context.Context, page *rod.Page, amount float64) error {
	// Use configured scroll speed or default
	scrollSpeed := 1.5
	if s.config != nil && s.config.ScrollSpeed > 0 {
		scrollSpeed = s.config.ScrollSpeed
	}

	// Base step size adjusted by scroll speed
	baseStepSize := 50.0 / scrollSpeed
	steps := int(amount / baseStepSize)
	if steps < 0 {
		steps = -steps
	}
	if steps < 3 {
		steps = 3
	}

	direction := 1.0
	if amount < 0 {
		direction = -1.0
	}

	// Delay ranges adjusted by scroll speed (lower speed = longer delays)
	minDelayMs := 30 + int(20*(2.0-scrollSpeed))
	maxDelayMs := 80 + int(30*(2.0-scrollSpeed))
	if minDelayMs < 10 {
		minDelayMs = 10
	}
	if maxDelayMs < minDelayMs {
		maxDelayMs = minDelayMs + 20
	}

	for i := 0; i < steps; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Variable scroll amount per step with jitter
		jitter := float64(rand.Intn(30)-15) / 10.0 // -1.5 to +1.5 jitter
		stepAmount := (baseStepSize + jitter) * direction
		page.Mouse.MustScroll(0, stepAmount)

		// Variable delay between scroll steps
		delay := time.Duration(minDelayMs+rand.Intn(maxDelayMs-minDelayMs)) * time.Millisecond
		time.Sleep(delay)
	}

	return nil
}

// ScrollToElement scrolls to bring an element into view.
func (s *ScrollSimulator) ScrollToElement(ctx context.Context, page *rod.Page, el *rod.Element) error {
	return el.ScrollIntoView()
}
