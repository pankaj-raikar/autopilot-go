// Package search provides result parsing.
package search

import (
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/pankajraikar/autopilot/internal/storage"
)

// Parser parses LinkedIn search results.
type Parser struct{}

// NewParser creates a new parser.
func NewParser() *Parser {
	return &Parser{}
}

// ParseResults parses search results from the page.
func (p *Parser) ParseResults(page *rod.Page) ([]storage.Profile, error) {
	var profiles []storage.Profile

	// Wait for results
	time.Sleep(2 * time.Second)

	// Find all result items
	items, err := page.Elements(".search-results-container .entity-result")
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		profile, err := p.parseResultItem(item)
		if err != nil {
			continue // Skip failed items
		}
		profiles = append(profiles, profile)
	}

	return profiles, nil
}

// parseResultItem parses a single search result.
func (p *Parser) parseResultItem(item *rod.Element) (storage.Profile, error) {
	profile := storage.Profile{}

	// Get profile link
	link, err := item.Element("a.app-aware-link")
	if err == nil {
		href, _ := link.Attribute("href")
		if href != nil {
			profile.LinkedInURL = p.cleanProfileURL(*href)
			profile.ProfileID = p.extractProfileID(*href)
			profile.URL = profile.LinkedInURL
		}
	}

	// Get name
	nameElem, err := item.Element(".entity-result__title-text a span[aria-hidden='true']")
	if err == nil {
		profile.Name, _ = nameElem.Text()
		profile.Name = strings.TrimSpace(profile.Name)
	}

	// Get headline (title)
	headlineElem, err := item.Element(".entity-result__primary-subtitle")
	if err == nil {
		profile.Headline, _ = headlineElem.Text()
		profile.Headline = strings.TrimSpace(profile.Headline)
	}

	// Get location
	locationElem, err := item.Element(".entity-result__secondary-subtitle")
	if err == nil {
		profile.Location, _ = locationElem.Text()
		profile.Location = strings.TrimSpace(profile.Location)
	}

	// Get company from headline if possible
	if profile.Headline != "" {
		parts := strings.Split(profile.Headline, " at ")
		if len(parts) > 1 {
			profile.Company = strings.TrimSpace(parts[1])
		}
	}

	profile.CreatedAt = time.Now()
	profile.UpdatedAt = time.Now()

	return profile, nil
}

// cleanProfileURL cleans the profile URL.
func (p *Parser) cleanProfileURL(rawURL string) string {
	// Remove query parameters
	if idx := strings.Index(rawURL, "?"); idx != -1 {
		rawURL = rawURL[:idx]
	}
	return strings.TrimSpace(rawURL)
}

// extractProfileID extracts the profile ID from URL.
func (p *Parser) extractProfileID(rawURL string) string {
	// URL format: /in/profile-id/
	rawURL = strings.TrimSuffix(rawURL, "/")
	parts := strings.Split(rawURL, "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return ""
}
