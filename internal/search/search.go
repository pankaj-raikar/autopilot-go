// Package search provides LinkedIn search functionality.
package search

import (
	"fmt"
	"net/url"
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
	s.engine.SimpleRandomDelay(1000, 2000)

	if err := page.Navigate(searchURL); err != nil {
		return fmt.Errorf("failed to navigate to search: %w", err)
	}

	// Wait for results to load
	time.Sleep(3 * time.Second)

	// Scroll to load more results
	s.engine.SimulateScroll(page)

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

	query.Set("origin", "GLOBAL_SEARCH_HEADER")

	return baseURL + query.Encode()
}

// GetResultCount returns the number of search results.
func (s *Searcher) GetResultCount(page *rod.Page) (int, error) {
	// Try to find result count element
	elem, err := page.Timeout(5 * time.Second).Element(".search-results-container h2")
	if err != nil {
		return 0, fmt.Errorf("failed to find result count: %w", err)
	}

	text, err := elem.Text()
	if err != nil {
		return 0, fmt.Errorf("failed to get result text: %w", err)
	}

	// Parse count from text (e.g., "About 1,234 results")
	count := 0
	for _, ch := range text {
		if ch >= '0' && ch <= '9' {
			count = count*10 + int(ch-'0')
		}
	}

	return count, nil
}

// HasResults checks if search has results.
func (s *Searcher) HasResults(page *rod.Page) bool {
	_, err := page.Timeout(3 * time.Second).Element(".search-results-container .entity-result")
	return err == nil
}
