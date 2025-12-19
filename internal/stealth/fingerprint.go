// Package stealth provides browser fingerprint masking.
package stealth

import (
	"github.com/go-rod/rod"
)

// ApplyFingerprint applies fingerprint masking to the page.
func ApplyFingerprint(page *rod.Page) error {
	script := `
		// Hide webdriver
		Object.defineProperty(navigator, 'webdriver', {
			get: () => undefined
		});
		
		// Fake plugins
		Object.defineProperty(navigator, 'plugins', {
			get: () => [1, 2, 3, 4, 5]
		});
		
		// Fake languages
		Object.defineProperty(navigator, 'languages', {
			get: () => ['en-US', 'en']
		});
		
		// Override permissions
		const originalQuery = window.navigator.permissions.query;
		window.navigator.permissions.query = (parameters) => (
			parameters.name === 'notifications' ?
				Promise.resolve({ state: Notification.permission }) :
				originalQuery.call(window.navigator.permissions, parameters)
		);
	`
	_, err := page.Eval(script)
	return err
}
