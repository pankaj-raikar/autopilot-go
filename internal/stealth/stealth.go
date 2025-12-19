// Package stealth provides anti-detection techniques.
package stealth

import (
	"context"
	"math/rand"
	"time"

	"github.com/go-rod/rod"
	"github.com/pankajraikar/autopilot/config"
	"github.com/pankajraikar/autopilot/pkg/logger"
)

// Engine coordinates all stealth techniques.
type Engine struct {
	config   *config.StealthConfig
	log      *logger.Logger
	mouse    *MouseSimulator
	typing   *TypingSimulator
	timing   *TimingSimulator
	scroll   *ScrollSimulator
	schedule *ScheduleManager
}

// NewEngine creates a new stealth engine.
func NewEngine(cfg *config.StealthConfig, log *logger.Logger) *Engine {
	return &Engine{
		config:   cfg,
		log:      log,
		mouse:    NewMouseSimulator(cfg, 0, 0),
		typing:   NewTypingSimulator(cfg),
		timing:   NewTimingSimulator(cfg),
		scroll:   NewScrollSimulator(cfg),
		schedule: NewScheduleManager(),
	}
}

// NewDefaultEngine creates a stealth engine with defaults.
func NewDefaultEngine() *Engine {
	cfg := &config.StealthConfig{
		MouseSpeed:      1.0,
		TypingSpeedMin:  50,
		TypingSpeedMax:  150,
		MinDelay:        500,
		MaxDelay:        2000,
		TypoProbability: 0.01,
		ScrollSpeed:     1.5,
	}
	log := logger.New("info", "console")
	return NewEngine(cfg, log)
}

// ApplyFingerprint applies browser fingerprint masking.
func (e *Engine) ApplyFingerprint(ctx context.Context, page *rod.Page) error {
	script := `
		(function() {
			Object.defineProperty(navigator, 'webdriver', {
				get: function() { return undefined; }
			});
			
			Object.defineProperty(navigator, 'plugins', {
				get: function() {
					return {
						0: { name: 'Chrome PDF Plugin', filename: 'internal-pdf-viewer', description: 'Portable Document Format' },
						1: { name: 'Chrome PDF Viewer', filename: 'mhjfbmdgcfjbbpaeojofohoefgiehjai', description: '' },
						length: 2
					};
				}
			});
			
			Object.defineProperty(navigator, 'languages', {
				get: function() { return ['en-US', 'en']; }
			});
		})();
	`
	_, err := page.Eval(script)
	return err
}

// MoveMouse moves mouse with Bézier curve.
func (e *Engine) MoveMouse(ctx context.Context, page *rod.Page, x, y float64) error {
	return e.mouse.MoveTo(ctx, page, x, y)
}

// InitializeMousePosition initializes the mouse position from the current cursor location.
// This should be called once after a page is loaded to avoid unnatural first movements.
func (e *Engine) InitializeMousePosition(ctx context.Context, page *rod.Page) error {
	return e.mouse.InitializePosition(ctx, page)
}

// TypeText types text with realistic delays.
func (e *Engine) TypeText(ctx context.Context, page *rod.Page, text string) error {
	return e.typing.Type(ctx, page, text)
}

// RandomDelay applies a random delay.
func (e *Engine) RandomDelay(ctx context.Context) error {
	return e.timing.RandomDelay(ctx)
}

// ThinkDelay simulates thinking time.
func (e *Engine) ThinkDelay(ctx context.Context) error {
	return e.timing.ThinkDelay(ctx)
}

// ActionDelay delay between actions.
func (e *Engine) ActionDelay(ctx context.Context) error {
	return e.timing.ActionDelay(ctx)
}

// PageLoadDelay delay after page load.
func (e *Engine) PageLoadDelay(ctx context.Context) error {
	return e.timing.PageLoadDelay(ctx)
}

// ConnectionRequestDelay delay after connection request.
func (e *Engine) ConnectionRequestDelay(ctx context.Context) error {
	delay := time.Duration(30+rand.Intn(60)) * time.Second
	return sleep(ctx, delay)
}

// Scroll scrolls the page.
func (e *Engine) Scroll(ctx context.Context, page *rod.Page, amount float64) error {
	return e.scroll.Scroll(ctx, page, amount)
}

// HoverElement hovers over an element.
func (e *Engine) HoverElement(ctx context.Context, page *rod.Page, el *rod.Element) error {
	box, err := el.Shape()
	if err != nil {
		return err
	}
	if len(box.Quads) == 0 {
		e.log.Warn("element has no quads, skipping hover")
		return nil
	}
	x := box.Quads[0][0]
	y := box.Quads[0][1]
	return e.MoveMouse(ctx, page, x, y)
}

// ClickElement clicks an element with stealth.
func (e *Engine) ClickElement(ctx context.Context, page *rod.Page, el *rod.Element) error {
	if err := e.HoverElement(ctx, page, el); err != nil {
		return err
	}
	if err := e.ThinkDelay(ctx); err != nil {
		return err
	}
	return el.Click("left", 1)
}

// IsWithinBusinessHours checks if within business hours.
func (e *Engine) IsWithinBusinessHours() bool {
	return e.schedule.IsWithinBusinessHours()
}

// SimulateScroll scrolls the page with human-like behavior.
func (e *Engine) SimulateScroll(ctx context.Context, page *rod.Page) error {
	if err := e.scroll.Scroll(ctx, page, 300); err != nil {
		return err
	}
	if err := e.timing.RandomDelay(ctx); err != nil {
		return err
	}
	return e.scroll.Scroll(ctx, page, 200)
}

// SimpleRandomDelay applies a random delay in the given range.
func (e *Engine) SimpleRandomDelay(ctx context.Context, minMs, maxMs int) error {
	if maxMs <= minMs {
		maxMs = minMs + 1
	}
	delay := time.Duration(minMs+rand.Intn(maxMs-minMs)) * time.Millisecond
	return sleep(ctx, delay)
}

func sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}
