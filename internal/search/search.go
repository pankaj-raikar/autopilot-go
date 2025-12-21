// Package search provides LinkedIn search functionality.
package search

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-rod/rod"
	"github.com/pankajraikar/autopilot/internal/stealth"
)

// Searcher handles LinkedIn search operations.
type Searcher struct {
	engine *stealth.Engine
}

// NewSearcher creates a new searcher.
func NewSearcher(engine *stealth.Engine) *Searcher {
	return &Searcher{
		engine: engine,
	}
}

// SearchParams contains search parameters.
type SearchParams struct {
	Keywords    string
	Location    string
	Industry    string
	Title       string
	Company     string
	School      string
	Connections string // 1st, 2nd, 3rd
}

// Search performs a LinkedIn people search.
func (s *Searcher) Search(page *rod.Page, params SearchParams) error {
	// Build search URL
	searchURL := s.buildSearchURL(params)

	// Navigate with human-like delay
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	s.engine.SimpleRandomDelay(ctx, 1000, 2000)

	if err := page.Navigate(searchURL); err != nil {
		return fmt.Errorf("failed to navigate to search: %w", err)
	}

	// Ensure the navigation finishes loading before we wait for results
	if err := page.Timeout(20 * time.Second).WaitLoad(); err != nil {
		return fmt.Errorf("search page did not finish loading: %w", err)
	}

	// Wait for results container to load (LinkedIn sometimes uses different wrappers)
	if err := waitForResults(page, 60*time.Second); err != nil {
		return fmt.Errorf("search results failed to load: %w", err)
	}

	// Scroll to load more results

	s.engine.SimulateScroll(ctx, page)

	return nil
}

// buildSearchURL constructs the LinkedIn search URL.
func (s *Searcher) buildSearchURL(params SearchParams) string {
	baseURL := "https://www.linkedin.com/search/results/people/?"
	query := url.Values{}

	if params.Keywords != "" {
		query.Set("keywords", params.Keywords)
	}
	if params.Location != "" {
		query.Set("geoUrn", params.Location)
	}
	if params.Industry != "" {
		query.Set("industry", params.Industry)
	}
	if params.Title != "" {
		query.Set("title", params.Title)
	}
	if params.Company != "" {
		query.Set("company", params.Company)
	}
	if params.School != "" {
		query.Set("schoolFilter", params.School)
	}
	if params.Connections != "" {
		query.Set("connectionOf", params.Connections)
	}

	query.Set("origin", "GLOBAL_SEARCH_HEADER")

	return baseURL + query.Encode()
}

// GetResultCount returns the number of search results.
func (s *Searcher) GetResultCount(page *rod.Page) (int, error) {
	// Try multiple selectors for result count based on current LinkedIn DOM
	selectors := []string{
		// Current LinkedIn selectors
		".search-results-container h2",
		"div[aria-label*='results'] h2",
		"h2[aria-label*='results']",
		"span[aria-label*='results']",
		// Fallback selectors
		".search-results__total",
		".search-results-container .search-results__total",
	}

	var text string
	var err error

	for _, sel := range selectors {
		if elem, findErr := page.Timeout(3 * time.Second).Element(sel); findErr == nil {
			if text, err = elem.Text(); err == nil && text != "" {
				break
			}
		}
	}

	if text == "" {
		return 0, fmt.Errorf("failed to find result count with any selector")
	}

	// Parse count from text (e.g., "About 1,234 results", "1,234 results")
	re := regexp.MustCompile(`[\d,]+`)
	match := re.FindString(text)
	if match == "" {
		return 0, fmt.Errorf("no numeric count found in text: %s", text)
	}

	// Remove commas and parse
	numStr := strings.ReplaceAll(match, ",", "")
	count, err := strconv.Atoi(numStr)
	if err != nil {
		return 0, fmt.Errorf("failed to parse count: %w", err)
	}

	return count, nil
}

// HasResults checks if search has results.
func (s *Searcher) HasResults(page *rod.Page) bool {
	// Try updated selectors for search results
	selectors := []string{
		// Current LinkedIn selectors
		"a[href*='/in/'][href*='/search/']",
		"li.reusable-search__result-container",
		".reusable-search__result-container",
		// Fallback selectors
		".search-results-container a[href*='/in/']",
		".entity-result",
	}
	for _, sel := range selectors {
		if els, err := page.Timeout(3 * time.Second).Elements(sel); err == nil && len(els) > 0 {
			return true
		}
	}
	return false
}

// waitForResults waits for any known LinkedIn search results container to appear.
func waitForResults(page *rod.Page, timeout time.Duration) error {
	var wg sync.WaitGroup

	// Try to dismiss modals first (non-blocking)
	wg.Add(2)
	go func() {
		defer wg.Done()
		if modalDismiss, err := page.Timeout(500 * time.Millisecond).Element("button[aria-label='Dismiss']"); err == nil {
			_ = modalDismiss.Click("left", 1)
		}
	}()
	go func() {
		defer wg.Done()
		if gotIt, err := page.Timeout(500 * time.Millisecond).Element("button[aria-label='Got it']"); err == nil {
			_ = gotIt.Click("left", 1)
		}
	}()

	wg.Wait() // Wait for modal dismissal attempts to complete

	// Check for login/checkpoint redirect first
	if _, err := page.Timeout(1 * time.Second).Element("#username"); err == nil {
		return fmt.Errorf("login page detected (session likely expired)")
	}
	if _, err := page.Timeout(1 * time.Second).Element(".checkpoint-content"); err == nil {
		return fmt.Errorf("checkpoint page detected")
	}

	// Updated selectors based on current LinkedIn DOM structure
	// Primary check: Look for profile links directly (most reliable)
	if els, err := page.Timeout(timeout).Elements("a[href*='/in/'][href*='/search/']"); err == nil && len(els) > 0 {
		return nil
	}

	// Fallback: Try various container selectors based on DOM analysis
	selectors := []string{
		// Current LinkedIn search result containers
		"ul.reusable-search__entity-result-list",
		"div.reusable-search__entity-result-list",
		"li.reusable-search__result-container",
		".reusable-search__result-container",
		// Legacy selectors that might still work
		".search-results-container",
		".search-marvel-srp",
		"main[aria-label='Search results']",
		// Generic result containers
		"[data-urn*='person']",
		"[data-test-id*='search-result']",
	}

	// Try each selector with shorter timeout for faster fallback
	for _, sel := range selectors {
		if _, err := page.Timeout(3 * time.Second).Element(sel); err == nil {
			return nil
		}
	}

	// Final fallback: Check if page has any profile links at all
	if _, err := page.Timeout(2 * time.Second).Element("a[href*='/in/']"); err == nil {
		return nil // Found profile links, consider it success
	}

	return fmt.Errorf("no results container found within %s", timeout)
}
