// Package search provides pagination handling.
package search

import (
	"fmt"
	"time"

	"github.com/go-rod/rod"
	"github.com/pankajraikar/autopilot/internal/stealth"
)

// Paginator handles search result pagination.
type Paginator struct {
	engine      *stealth.Engine
	currentPage int
	maxPages    int
}

// NewPaginator creates a new paginator.
func NewPaginator(engine *stealth.Engine, maxPages int) *Paginator {
	return &Paginator{
		engine:      engine,
		currentPage: 1,
		maxPages:    maxPages,
	}
}

// CurrentPage returns the current page number.
func (p *Paginator) CurrentPage() int {
	return p.currentPage
}

// HasNextPage checks if there's a next page.
func (p *Paginator) HasNextPage(page *rod.Page) bool {
	if p.currentPage >= p.maxPages {
		return false
	}

	// Check for next button
	_, err := page.Timeout(2 * time.Second).Element("button[aria-label='Next']")
	return err == nil
}

// NextPage navigates to the next page.
func (p *Paginator) NextPage(page *rod.Page) error {
	if !p.HasNextPage(page) {
		return fmt.Errorf("no next page available")
	}

	// Find and click next button
	nextBtn, err := page.Element("button[aria-label='Next']")
	if err != nil {
		return fmt.Errorf("failed to find next button: %w", err)
	}

	// Scroll to button first
	if err := nextBtn.ScrollIntoView(); err != nil {
		return fmt.Errorf("failed to scroll to next button: %w", err)
	}

	p.engine.SimpleRandomDelay(500, 1000)

	if err := nextBtn.Click("left", 1); err != nil {
		return fmt.Errorf("failed to click next button: %w", err)
	}

	p.currentPage++

	// Wait for new results
	time.Sleep(3 * time.Second)

	// Simulate human scrolling
	p.engine.SimulateScroll(page)

	return nil
}

// GoToPage navigates to a specific page.
func (p *Paginator) GoToPage(page *rod.Page, pageNum int) error {
	if pageNum < 1 || pageNum > p.maxPages {
		return fmt.Errorf("invalid page number: %d", pageNum)
	}

	// Try to find page button
	selector := fmt.Sprintf("button[aria-label='Page %d']", pageNum)
	pageBtn, err := page.Timeout(2 * time.Second).Element(selector)
	if err != nil {
		return fmt.Errorf("page %d not available", pageNum)
	}

	if err := pageBtn.ScrollIntoView(); err != nil {
		return fmt.Errorf("failed to scroll to page button: %w", err)
	}

	p.engine.SimpleRandomDelay(500, 1000)

	if err := pageBtn.Click("left", 1); err != nil {
		return fmt.Errorf("failed to click page button: %w", err)
	}

	p.currentPage = pageNum

	time.Sleep(3 * time.Second)

	return nil
}

// Reset resets the paginator.
func (p *Paginator) Reset() {
	p.currentPage = 1
}
