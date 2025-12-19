// Package browser provides page utilities.
package browser

import (
	"strings"
	"time"

	"github.com/go-rod/rod"
)

// IsLoggedIn checks if user is logged in to LinkedIn.
func IsLoggedIn(page *rod.Page) bool {
	url, err := page.Info()
	if err != nil {
		return false
	}
	return strings.Contains(url.URL, "linkedin.com/feed") ||
		strings.Contains(url.URL, "linkedin.com/mynetwork")
}

// WaitForNavigation waits for page navigation.
func WaitForNavigation(page *rod.Page, timeout time.Duration) error {
	page.Timeout(timeout)
	return page.WaitLoad()
}

// ScrollToElement scrolls element into view.
func ScrollToElement(page *rod.Page, el *rod.Element) error {
	return el.ScrollIntoView()
}
