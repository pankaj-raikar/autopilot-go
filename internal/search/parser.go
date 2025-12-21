// Package search provides result parsing.
package search

import (
	"fmt"
	"strings"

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
// Uses documented DOM structure from linkedin-dom-structure.md
func (p *Parser) ParseResults(page *rod.Page) ([]storage.Profile, error) {
	var profiles []storage.Profile

	// Wait for results to fully load
	// time.Sleep(2 * time.Second)

	// Wait for search results container to be visible
	page.MustElement("ul.reusable-search__entity-result-list").WaitVisible()

	// Updated selectors based on current LinkedIn DOM analysis
	selectors := []string{
		// Primary: Profile links in search results (most reliable)
		"a[href*='/in/'][href*='/search/']",
		// Current LinkedIn search result containers
		"li.reusable-search__result-container a[href*='/in/']",
		".reusable-search__result-container a[href*='/in/']",
		// Fallback: Container elements
		"li.reusable-search__result-container",
		"ul.reusable-search__entity-result-list > li",
		"div.reusable-search__entity-result-list > div",
		// Legacy fallbacks
		".entity-result a[href*='/in/']",
		".entity-result",
		// Generic profile links
		"a[href*='/in/']",
	}

	var items rod.Elements
	var err error

	// Try each selector until we find results
	for _, sel := range selectors {
		items, err = page.Elements(sel)
		if err == nil && len(items) > 0 {
			break
		}
	}

	if len(items) == 0 {
		return nil, fmt.Errorf("no search results found with any selector")
	}

	for _, item := range items {
		profile, err := p.parseResultItem(item)
		if err != nil {
			continue // Skip failed items
		}
		// Only add if we got a valid profile with a name
		if profile.Name != "" {
			profiles = append(profiles, profile)
		}
	}

	return profiles, nil
}

// parseResultItem parses a single search result.
// DOM structure per linkedin-dom-structure.md:
// - Profile links contain /in/{vanity-name}/ in href
// - Name, headline, location are in text content
// - Connect button is a link to /preload/search-custom-invite/?vanityName={name}
func (p *Parser) parseResultItem(item *rod.Element) (storage.Profile, error) {
	profile := storage.Profile{}

	// Get href attribute - could be on the item itself or a child link
	href, err := item.Attribute("href")
	if err != nil || href == nil || *href == "" {
		// Try to find profile link within the item
		if link, linkErr := item.Element("a[href*='/in/']"); linkErr == nil {
			href, err = link.Attribute("href")
		}
	}

	if href != nil && *href != "" {
		profile.LinkedInURL = p.cleanProfileURL(*href)
		profile.ProfileID = p.extractProfileID(*href)
		profile.URL = profile.LinkedInURL
	}

	// Get the full text content and parse it
	// LinkedIn search results typically have: Name • Connection degree \n Headline \n Location
	text, err := item.Text()
	if err == nil && text != "" {
		lines := strings.Split(strings.TrimSpace(text), "\n")

		// First line usually contains name (may include "• 1st", "• 2nd", etc.)
		if len(lines) > 0 {
			nameLine := strings.TrimSpace(lines[0])
			// Remove connection degree indicator
			if idx := strings.Index(nameLine, "•"); idx != -1 {
				nameLine = strings.TrimSpace(nameLine[:idx])
			}
			profile.Name = nameLine
		}

		// Second line is usually the headline/title
		if len(lines) > 1 {
			profile.Headline = strings.TrimSpace(lines[1])
		}

		// Third line is usually location
		if len(lines) > 2 {
			profile.Location = strings.TrimSpace(lines[2])
		}
	}

	// Extract company from headline if possible
	if profile.Headline != "" {
		profile.Company = p.extractCompany(profile.Headline)
	}

	return profile, nil
}

// extractCompany extracts company name from headline.
// Handles common formats like "Title at Company" or "Title @ Company"
func (p *Parser) extractCompany(headline string) string {
	headlineLower := strings.ToLower(headline)

	// Try common delimiters in order of preference
	delimiters := []string{" at ", " @ ", " chez ", " bei ", " en "}

	for _, delimiter := range delimiters {
		if idx := strings.Index(headlineLower, delimiter); idx != -1 {
			// Extract everything after the delimiter from original headline
			company := strings.TrimSpace(headline[idx+len(delimiter):])
			if company != "" {
				return company
			}
		}
	}
	return ""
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
