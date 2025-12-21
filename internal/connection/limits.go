// Package connection provides rate limiting.
package connection

import (
	"sync"
	"time"
)

// RateLimiter enforces connection request rate limits.
type RateLimiter struct {
	mu          sync.Mutex
	hourlyLimit int
	dailyLimit  int
	hourlyCount int
	dailyCount  int
	hourlyReset time.Time
	dailyReset  time.Time
}

// NewRateLimiter creates a new rate limiter.
func NewRateLimiter(hourly, daily int) *RateLimiter {
	if hourly <= 0 || daily <= 0 {
		panic("limits must be positive")
	}
	now := time.Now()
	return &RateLimiter{
		hourlyLimit: hourly,
		dailyLimit:  daily,
		hourlyReset: now.Add(time.Hour),
		dailyReset:  now.Add(24 * time.Hour),
	}
}

// TryAcquire attempts to acquire a rate limit token.
// Returns true if successful, false if limit reached.
func (r *RateLimiter) TryAcquire() bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.maybeReset()

	if r.hourlyCount < r.hourlyLimit && r.dailyCount < r.dailyLimit {
		r.hourlyCount++
		r.dailyCount++
		return true
	}
	return false
}

// maybeReset resets counters if time has elapsed.
func (r *RateLimiter) maybeReset() {
	now := time.Now()

	if now.After(r.hourlyReset) {
		r.hourlyCount = 0
		r.hourlyReset = now.Add(time.Hour)
	}

	if now.After(r.dailyReset) {
		r.dailyCount = 0
		r.dailyReset = now.Add(24 * time.Hour)
	}
}

// GetLimits returns current limit status.
func (r *RateLimiter) GetLimits() LimitStatus {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.maybeReset()

	// Clamp remaining values to zero to handle edge cases where counts exceed limits
	hourlyRemaining := r.hourlyLimit - r.hourlyCount
	if hourlyRemaining < 0 {
		hourlyRemaining = 0
	}
	dailyRemaining := r.dailyLimit - r.dailyCount
	if dailyRemaining < 0 {
		dailyRemaining = 0
	}

	return LimitStatus{
		HourlyRemaining: hourlyRemaining,
		DailyRemaining:  dailyRemaining,
		HourlyReset:     r.hourlyReset,
		DailyReset:      r.dailyReset,
	}
}

// LimitStatus represents current rate limit status.
type LimitStatus struct {
	HourlyRemaining int
	DailyRemaining  int
	HourlyReset     time.Time
	DailyReset      time.Time
}

// WaitForReset returns duration until next reset.
func (r *RateLimiter) WaitForReset() time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.maybeReset()
	now := time.Now()

	if r.hourlyCount >= r.hourlyLimit {
		return r.hourlyReset.Sub(now)
	}

	if r.dailyCount >= r.dailyLimit {
		return r.dailyReset.Sub(now)
	}

	return 0
}

// SetLimits updates the rate limits.
func (r *RateLimiter) SetLimits(hourly, daily int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if hourly <= 0 || daily <= 0 {
		panic("limits must be positive")
	}

	r.hourlyLimit = hourly
	r.dailyLimit = daily

	// Optional: Reset counts if they exceed new limits
	if r.hourlyCount > hourly {
		r.hourlyCount = hourly
	}
	if r.dailyCount > daily {
		r.dailyCount = daily
	}
}

// Reset resets all counters.
func (r *RateLimiter) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	r.hourlyCount = 0
	r.dailyCount = 0
	r.hourlyReset = now.Add(time.Hour)
	r.dailyReset = now.Add(24 * time.Hour)
}
