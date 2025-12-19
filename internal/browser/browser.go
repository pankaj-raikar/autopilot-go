// Package browser provides browser automation.
package browser

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
)

// Options for browser initialization.
type Options struct {
	Headless  bool
	UserAgent string
	ProxyURL  string
}

// Browser wraps rod browser for LinkedIn automation.
type Browser struct {
	browser *rod.Browser
	page    *rod.Page
	options Options
}

// New creates a new browser instance.
func New(headless bool) (*Browser, error) {
	return NewBrowser(Options{Headless: headless})
}

// NewBrowser creates a new browser with options.
func NewBrowser(opts Options) (*Browser, error) {
	l := launcher.New().Headless(opts.Headless)

	if opts.ProxyURL != "" {
		l = l.Proxy(opts.ProxyURL)
	}

	url, err := l.Launch()
	if err != nil {
		return nil, fmt.Errorf("launching browser: %w", err)
	}

	browser := rod.New().ControlURL(url)
	if err := browser.Connect(); err != nil {
		return nil, fmt.Errorf("connecting to browser: %w", err)
	}

	page, err := browser.Page(proto.TargetCreateTarget{URL: "about:blank"})
	if err != nil {
		return nil, fmt.Errorf("creating page: %w", err)
	}

	// Set user agent if provided
	if opts.UserAgent != "" {
		if err := page.SetUserAgent(&proto.NetworkSetUserAgentOverride{
			UserAgent: opts.UserAgent,
		}); err != nil {
			return nil, fmt.Errorf("setting user agent: %w", err)
		}
	}

	return &Browser{browser: browser, page: page, options: opts}, nil
}

// NewPage creates a new page.
func (b *Browser) NewPage() (*rod.Page, error) {
	page, err := b.browser.Page(proto.TargetCreateTarget{URL: "about:blank"})
	if err != nil {
		return nil, fmt.Errorf("creating page: %w", err)
	}

	if b.options.UserAgent != "" {
		if err := page.SetUserAgent(&proto.NetworkSetUserAgentOverride{
			UserAgent: b.options.UserAgent,
		}); err != nil {
			return nil, fmt.Errorf("setting user agent: %w", err)
		}
	}

	return page, nil
}

// Navigate navigates to a URL.
func (b *Browser) Navigate(ctx context.Context, url string) error {
	return b.page.Context(ctx).Navigate(url)
}

// WaitForElement waits for an element to appear.
func (b *Browser) WaitForElement(selector string, timeout time.Duration) (*rod.Element, error) {
	return b.page.Timeout(timeout).Element(selector)
}

// Click clicks an element.
func (b *Browser) Click(selector string) error {
	el, err := b.page.Element(selector)
	if err != nil {
		return err
	}
	return el.Click(proto.InputMouseButtonLeft, 1)
}

// Input types into an element.
func (b *Browser) Input(selector, text string) error {
	el, err := b.page.Element(selector)
	if err != nil {
		return err
	}
	return el.Input(text)
}

// GetElement gets an element by selector.
func (b *Browser) GetElement(selector string) (*rod.Element, error) {
	return b.page.Element(selector)
}

// ElementExists checks if an element exists.
func (b *Browser) ElementExists(selector string) (bool, error) {
	has, _, err := b.page.Has(selector)
	return has, err
}

// GetRodPage returns the underlying rod page.
func (b *Browser) GetRodPage() (*rod.Page, error) {
	return b.page, nil
}

// GetCookies gets all cookies.
func (b *Browser) GetCookies() ([]*proto.NetworkCookie, error) {
	return b.page.Cookies(nil)
}

// SetCookies sets cookies.
func (b *Browser) SetCookies(cookies []*proto.NetworkCookieParam) error {
	return b.page.SetCookies(cookies)
}

// Close closes the browser.
func (b *Browser) Close() error {
	return b.browser.Close()
}

// Screenshot takes a screenshot.
func (b *Browser) Screenshot(path string) error {
	data, err := b.page.Screenshot(false, nil)
	if err != nil {
		return err
	}
	_ = data
	return os.WriteFile(path, data, 0644)
}

// GetURL returns current URL.
func (b *Browser) GetURL() string {
	info, err := b.page.Info()
	if err != nil {
		return ""
	}
	return info.URL
}
