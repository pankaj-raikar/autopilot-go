// Package browser provides page utilities.
package browser

import (
	"strings"
	"time"

	"github.com/go-rod/rod"
)

// IsLoggedIn checks if user is logged in to LinkedIn.
// Returns false on error or if unable to determine login status.
func IsLoggedIn(page *rod.Page) bool {
	url, err := page.Info()
	if err != nil {
		return false
	}
	// Check for logged-out indicators instead
	urlStr := strings.ToLower(url.URL)
	return !strings.Contains(urlStr, "/login") &&
		!strings.Contains(urlStr, "/signup") &&
		!strings.Contains(urlStr, "/uas/login") &&
		strings.Contains(urlStr, "linkedin.com")
}

// WaitForNavigation waits for page navigation.
func WaitForNavigation(page *rod.Page, timeout time.Duration) error {
	return page.Timeout(timeout).WaitLoad()
}

// ScrollToElement scrolls element into view.
func ScrollToElement(el *rod.Element) error {
	return el.ScrollIntoView()
}
