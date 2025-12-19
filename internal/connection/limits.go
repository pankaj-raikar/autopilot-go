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
	now := time.Now()
	return &RateLimiter{
		hourlyLimit: hourly,
		dailyLimit:  daily,
		hourlyReset: now.Add(time.Hour),
		dailyReset:  now.Add(24 * time.Hour),
	}
}

// CanSend checks if a request can be sent.
func (r *RateLimiter) CanSend() bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.maybeReset()

	return r.hourlyCount < r.hourlyLimit && r.dailyCount < r.dailyLimit
}

// RecordSend records a sent request.
func (r *RateLimiter) RecordSend() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.maybeReset()

	r.hourlyCount++
	r.dailyCount++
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

	return LimitStatus{
		HourlyRemaining: r.hourlyLimit - r.hourlyCount,
		DailyRemaining:  r.dailyLimit - r.dailyCount,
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

	r.hourlyLimit = hourly
	r.dailyLimit = daily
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
