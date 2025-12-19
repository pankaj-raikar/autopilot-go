// Package stealth provides timing delays.
package stealth

import (
	"context"
	"math"
	"math/rand"
	"time"

	"github.com/pankajraikar/autopilot/config"
)

// TimingSimulator provides human-like timing delays.
type TimingSimulator struct {
	config *config.StealthConfig
}

// NewTimingSimulator creates a new timing simulator.
func NewTimingSimulator(cfg *config.StealthConfig) *TimingSimulator {
	return &TimingSimulator{config: cfg}
}

// RandomDelay applies a random delay.
func (t *TimingSimulator) RandomDelay(ctx context.Context) error {
	min := t.config.MinDelay
	max := t.config.MaxDelay
	delay := time.Duration(min+rand.Intn(max-min)) * time.Millisecond
	return t.sleep(ctx, delay)
}

// ThinkDelay simulates thinking time (shorter).
func (t *TimingSimulator) ThinkDelay(ctx context.Context) error {
	delay := t.gaussianDelay(500, 200)
	return t.sleep(ctx, delay)
}

// ActionDelay delay between major actions.
func (t *TimingSimulator) ActionDelay(ctx context.Context) error {
	delay := t.gaussianDelay(2000, 500)
	return t.sleep(ctx, delay)
}

// PageLoadDelay delay after page loads.
func (t *TimingSimulator) PageLoadDelay(ctx context.Context) error {
	delay := t.gaussianDelay(3000, 1000)
	return t.sleep(ctx, delay)
}

// gaussianDelay generates a Gaussian-distributed delay.
func (t *TimingSimulator) gaussianDelay(mean, stdDev float64) time.Duration {
	// Box-Muller transform for Gaussian distribution
	u1 := rand.Float64()
	u2 := rand.Float64()
	z := math.Sqrt(-2*math.Log(u1)) * math.Cos(2*math.Pi*u2)

	delay := mean + z*stdDev
	if delay < 100 {
		delay = 100
	}

	return time.Duration(delay) * time.Millisecond
}

func (t *TimingSimulator) sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}
