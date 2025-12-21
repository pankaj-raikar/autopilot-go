// Package browser provides page utilities.
package browser

import (
	"strings"
	"time"

	"github.com/go-rod/rod"
)

// IsLoggedIn checks if user is logged in to LinkedIn.
func IsLoggedIn(page *rod.Page) (bool, error) {
	info, err := page.Info()
	if err != nil {
		return false, err
	}

	// First check URL
	urlStr := strings.ToLower(info.URL)
	if strings.Contains(urlStr, "/login") || strings.Contains(urlStr, "/signup") || strings.Contains(urlStr, "/uas/login") {
		return false, nil
	}

	// Verify by checking for logged-in DOM indicators
	hasNav, _, err := page.Has(".global-nav__me")
	if err != nil {
		return false, err
	}
	return hasNav, nil
}

// WaitForNavigation waits for page navigation.
func WaitForNavigation(page *rod.Page, timeout time.Duration) error {
	return page.Timeout(timeout).WaitLoad()
}

// ScrollToElement scrolls element into view.
func ScrollToElement(el *rod.Element) error {
	return el.ScrollIntoView()
}
