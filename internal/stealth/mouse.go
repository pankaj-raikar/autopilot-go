// Package stealth provides Bézier curve mouse movement.
package stealth

import (
	"context"
	"math"
	"math/rand"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	"github.com/pankajraikar/autopilot/config"
)

// MouseSimulator simulates human-like mouse movement.
type MouseSimulator struct {
	config *config.StealthConfig
	lastX  float64
	lastY  float64
}

// NewMouseSimulator creates a new mouse simulator.
func NewMouseSimulator(cfg *config.StealthConfig) *MouseSimulator {
	return &MouseSimulator{
		config: cfg,
		lastX:  0,
		lastY:  0,
	}
}

// MoveTo moves mouse to target using Bézier curve.
func (m *MouseSimulator) MoveTo(ctx context.Context, page *rod.Page, targetX, targetY float64) error {
	startX, startY := m.lastX, m.lastY

	// Generate control points for cubic Bézier
	cp1x := startX + (targetX-startX)*0.3 + (rand.Float64()-0.5)*100
	cp1y := startY + (targetY-startY)*0.3 + (rand.Float64()-0.5)*100
	cp2x := startX + (targetX-startX)*0.7 + (rand.Float64()-0.5)*100
	cp2y := startY + (targetY-startY)*0.7 + (rand.Float64()-0.5)*100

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

		page.Mouse.MustMoveTo(x, y)

		// Variable delay between movements
		delay := time.Duration(5+rand.Intn(15)) * time.Millisecond
		time.Sleep(delay)
	}

	m.lastX, m.lastY = targetX, targetY
	return nil
}

// Click clicks at current position.
func (m *MouseSimulator) Click(page *rod.Page) error {
	return page.Mouse.Click(proto.InputMouseButtonLeft, 1)
}
