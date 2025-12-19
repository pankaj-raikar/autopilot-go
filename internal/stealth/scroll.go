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
	steps := int(amount / 50)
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

	for i := 0; i < steps; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Variable scroll amount per step
		stepAmount := (50 + float64(rand.Intn(30))) * direction
		page.Mouse.MustScroll(0, stepAmount)

		// Variable delay between scroll steps
		delay := time.Duration(30+rand.Intn(50)) * time.Millisecond
		time.Sleep(delay)
	}

	return nil
}

// ScrollToElement scrolls to bring an element into view.
func (s *ScrollSimulator) ScrollToElement(ctx context.Context, page *rod.Page, el *rod.Element) error {
	return el.ScrollIntoView()
}
