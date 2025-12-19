// Package stealth provides business hours scheduling.
package stealth

import (
	"sync"
	"time"
)

// ScheduleManager manages business hours and breaks.
type ScheduleManager struct {
	mu         sync.RWMutex
	startHour  int
	endHour    int
	lastBreak  time.Time
	breakEvery time.Duration
}

// NewScheduleManager creates a new schedule manager.
func NewScheduleManager() *ScheduleManager {
	return &ScheduleManager{
		startHour:  9,
		endHour:    18,
		lastBreak:  time.Now(),
		breakEvery: 45 * time.Minute,
	}
}

// IsWithinBusinessHours checks if current time is within business hours.
func (s *ScheduleManager) IsWithinBusinessHours() bool {
	now := time.Now()
	hour := now.Hour()
	weekday := now.Weekday()

	// No weekends
	if weekday == time.Saturday || weekday == time.Sunday {
		return false
	}

	return hour >= s.startHour && hour < s.endHour
}

// ShouldTakeBreak checks if it's time for a break.
func (s *ScheduleManager) ShouldTakeBreak() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return time.Since(s.lastBreak) >= s.breakEvery
}

// TakeBreak records that a break was taken.
func (s *ScheduleManager) TakeBreak() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastBreak = time.Now()
}

// WaitForBusinessHours waits until business hours.
func (s *ScheduleManager) WaitForBusinessHours() time.Duration {
	if s.IsWithinBusinessHours() {
		return 0
	}

	now := time.Now()
	nextStart := time.Date(now.Year(), now.Month(), now.Day(), s.startHour, 0, 0, 0, now.Location())

	if now.Hour() >= s.endHour {
		nextStart = nextStart.Add(24 * time.Hour)
	}

	// Skip weekends
	for nextStart.Weekday() == time.Saturday || nextStart.Weekday() == time.Sunday {
		nextStart = nextStart.Add(24 * time.Hour)
	}

	return nextStart.Sub(now)
}
