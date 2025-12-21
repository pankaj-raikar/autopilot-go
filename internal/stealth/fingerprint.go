// Package stealth provides browser fingerprint masking.
package stealth

import (
	"github.com/go-rod/rod"
)

// fingerprintScript contains the stealth script that masks browser fingerprints.
// This script should be injected before page content loads to prevent detection.
const fingerprintScript = `
(function() {
	// Hide webdriver property - this is the most important detection vector
	Object.defineProperty(navigator, 'webdriver', {
		get: () => undefined,
		configurable: true
	});
	
	// Hide chrome property that indicates headless mode
	Object.defineProperty(navigator, 'chrome', {
		get: () => ({
			runtime: {}
		}),
		configurable: true
	});
	
	// Fake plugins array
	Object.defineProperty(navigator, 'plugins', {
		get: () => [
			{
				name: 'Chrome PDF Plugin',
				description: 'Portable Document Format',
				filename: 'internal-pdf-viewer'
			},
			{
				name: 'Chrome PDF Viewer',
				description: 'Portable Document Format',
				filename: 'mhjfbmdgcfjbbpaeojofohoefgiehjai'
			},
			{
				name: 'Native Client Executable',
				description: 'Native Client Executable',
				filename: 'internal-nacl-plugin'
			}
		],
		configurable: true
	});
	
	// Fake mimeTypes
	Object.defineProperty(navigator, 'mimeTypes', {
		get: () => [
			{type: 'application/x-google-chrome-pdf', enabledPlugin: 'Chrome PDF Plugin'},
			{type: 'application/pdf', enabledPlugin: 'Chrome PDF Plugin'}
		],
		configurable: true
	});
	
	// Fake languages
	Object.defineProperty(navigator, 'languages', {
		get: () => ['en-US', 'en'],
		configurable: true
	});
	
	// Override permissions query to avoid detection
	const originalQuery = window.navigator.permissions.query;
	window.navigator.permissions.query = (parameters) => (
		parameters.name === 'notifications' ?
			Promise.resolve({ state: Notification.permission }) :
			originalQuery.call(window.navigator.permissions, parameters)
	);
	
	// Hide headless mode indicators
	Object.defineProperty(navigator, 'headless', {
		get: () => false,
		configurable: true
	});
	
	// Mock some standard browser behaviors
	window.chrome = {
		runtime: {}
	};
})();
`

// ApplyFingerprint injects fingerprint masking to the page.
// Uses page.Eval which executes the script in the page context.
// For optimal timing, call this immediately after page creation or before navigation.
func ApplyFingerprint(page *rod.Page) error {
	_, err := page.Eval(fingerprintScript)
	return err
}

// ApplyFingerprintBeforeLoad is an alternative approach for multiple page loads.
// This can be extended to use CDP's Page.addScriptToEvaluateOnNewDocument for
// scripts that persist across navigations (requires browser context integration).
// For now, use ApplyFingerprint and call it early in page lifecycle.
func ApplyFingerprintBeforeLoad(page *rod.Page) error {
	// Execute the fingerprint masking script
	_, err := page.Eval(fingerprintScript)
	return err
}
