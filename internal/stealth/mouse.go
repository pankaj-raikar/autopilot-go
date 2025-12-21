// Package stealth provides Bézier curve mouse movement.
package stealth

import (
	"context"
	"math"
	"math/rand"
	"sync"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	"github.com/pankajraikar/autopilot/config"
)

// MouseSimulator simulates human-like mouse movement.
type MouseSimulator struct {
	config *config.StealthConfig
	mu     sync.Mutex
	lastX  float64
	lastY  float64
	rnd    *rand.Rand
	rndMu  sync.Mutex
}

// NewMouseSimulator creates a new mouse simulator with optional initial coordinates.
// If initialX and initialY are both 0, they default to (0, 0).
func NewMouseSimulator(cfg *config.StealthConfig, initialX, initialY float64) *MouseSimulator {
	return &MouseSimulator{
		config: cfg,
		lastX:  initialX,
		lastY:  initialY,
		rnd:    rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// InitializePosition sets the current mouse position from the page's cursor position.
// This should be called once after the page is loaded to avoid unnatural first movements.
func (m *MouseSimulator) InitializePosition(ctx context.Context, page *rod.Page) error {
	if page == nil || page.Mouse == nil {
		return nil // Gracefully skip if no page/mouse available
	}
	// Try to get cursor position via JavaScript evaluation
	pos, err := page.Eval(`() => ({ x: window.clientX || 0, y: window.clientY || 0 })`)
	if err != nil {
		// Fallback gracefully - position stays as initialized
		return nil
	}

	// Extract coordinates from the JSON value
	if pos != nil && !pos.Value.Nil() {
		coordsMap := pos.Value.Map()
		x, y := 0.0, 0.0
		if xCoord, ok := coordsMap["x"]; ok {
			x = xCoord.Num()
		}
		if yCoord, ok := coordsMap["y"]; ok {
			y = yCoord.Num()
		}

		m.mu.Lock()
		m.lastX = x
		m.lastY = y
		m.mu.Unlock()
	}
	return nil
}

// MoveTo moves mouse to target using Bézier curve.
func (m *MouseSimulator) MoveTo(ctx context.Context, page *rod.Page, targetX, targetY float64) error {
	// Acquire lock to read starting position
	m.mu.Lock()
	startX, startY := m.lastX, m.lastY
	m.mu.Unlock()

	// Generate control points for cubic Bézier
	m.rndMu.Lock()
	cp1x := startX + (targetX-startX)*0.3 + (m.rnd.Float64()-0.5)*100
	cp1y := startY + (targetY-startY)*0.3 + (m.rnd.Float64()-0.5)*100
	cp2x := startX + (targetX-startX)*0.7 + (m.rnd.Float64()-0.5)*100
	cp2y := startY + (targetY-startY)*0.7 + (m.rnd.Float64()-0.5)*100
	m.rndMu.Unlock()

	// Number of steps based on distance
	distance := math.Sqrt(math.Pow(targetX-startX, 2) + math.Pow(targetY-startY, 2))
	steps := int(distance / 10)
	if steps < 10 {
		steps = 10
	}
	if steps > 50 {
		steps = 50
	}

	for i := 0; i <= steps; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		t := float64(i) / float64(steps)

		// Cubic Bézier formula
		x := math.Pow(1-t, 3)*startX + 3*math.Pow(1-t, 2)*t*cp1x + 3*(1-t)*math.Pow(t, 2)*cp2x + math.Pow(t, 3)*targetX
		y := math.Pow(1-t, 3)*startY + 3*math.Pow(1-t, 2)*t*cp1y + 3*(1-t)*math.Pow(t, 2)*cp2y + math.Pow(t, 3)*targetY

		if err := page.Mouse.MoveTo(proto.Point{X: x, Y: y}); err != nil {
			return err
		}

		// Variable delay between movements (context-aware)
		m.rndMu.Lock()
		delay := time.Duration(5+m.rnd.Intn(15)) * time.Millisecond
		m.rndMu.Unlock()
		select {
		case <-time.After(delay):
			// Delay completed normally
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	// Acquire lock to update ending position
	m.mu.Lock()
	m.lastX, m.lastY = targetX, targetY
	m.mu.Unlock()
	return nil
}

// Click clicks at current position.
func (m *MouseSimulator) Click(page *rod.Page) error {
	if page == nil || page.Mouse == nil {
		return nil // or return an error
	}
	return page.Mouse.Click(proto.InputMouseButtonLeft, 1)
}
