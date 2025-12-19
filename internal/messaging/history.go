// Package messaging provides message history tracking.
package messaging

import (
	"fmt"
	"time"

	"github.com/pankajraikar/autopilot/internal/storage"
)

// History tracks messaging history and statistics.
type History struct {
	storage *storage.SQLiteStorage
}

// NewHistory creates a new history tracker.
func NewHistory(store *storage.SQLiteStorage) *History {
	if store == nil {
		return nil
	}
	return &History{
		storage: store,
	}
}

// GetRecentMessages returns recent messages.
func (h *History) GetRecentMessages(limit int) ([]storage.Message, error) {
	return h.storage.GetRecentMessages(limit)
}

// GetMessagesByProfile returns all messages for a profile.
func (h *History) GetMessagesByProfile(profileID int64) ([]storage.Message, error) {
	return h.storage.GetMessagesByProfile(profileID)
}

// GetStats returns messaging statistics.
func (h *History) GetStats() (MessageStats, error) {
	stats := MessageStats{}

	outbound, err := h.storage.GetMessagesByDirection("outbound")
	if err != nil {
		return MessageStats{}, fmt.Errorf("failed to get outbound messages: %w", err)
	}
	stats.Sent = len(outbound)

	inbound, err := h.storage.GetMessagesByDirection("inbound")
	if err != nil {
		return MessageStats{}, fmt.Errorf("failed to get inbound messages: %w", err)
	}
	stats.Received = len(inbound)

	stats.Total = stats.Sent + stats.Received

	if stats.Sent > 0 {
		stats.ResponseRate = float64(stats.Received) / float64(stats.Sent) * 100
	}

	return stats, nil
}

// MessageStats holds messaging statistics.
type MessageStats struct {
	Total        int
	Sent         int
	Received     int
	ResponseRate float64
}

// GetDailyStats returns stats for a specific day.
func (h *History) GetDailyStats(date time.Time) (MessageStats, error) {
	// This would require additional storage methods
	// For now, return empty stats
	return MessageStats{}, nil
}

// HasRecentConversation checks if there's recent conversation with a profile.
func (h *History) HasRecentConversation(profileID int64, within time.Duration) bool {
	messages, err := h.storage.GetMessagesByProfile(profileID)
	if err != nil || len(messages) == 0 {
		return false
	}

	// Find most recent message
	mostRecent := messages[0]
	for _, msg := range messages[1:] {
		if msg.SentAt.After(mostRecent.SentAt) {
			mostRecent = msg
		}
	}
	return time.Since(mostRecent.SentAt) < within
}

// GetUnansweredMessages returns outbound messages without response.
func (h *History) GetUnansweredMessages() ([]storage.Message, error) {
	outbound, err := h.storage.GetMessagesByDirection("outbound")
	if err != nil {
		return nil, err
	}

	var unanswered []storage.Message
	profilesWithResponse := make(map[string]bool)

	// Find profiles with inbound messages
	inbound, _ := h.storage.GetMessagesByDirection("inbound")
	for _, msg := range inbound {
		profilesWithResponse[msg.ProfileID] = true
	}

	// Filter outbound without response
	for _, msg := range outbound {
		if !profilesWithResponse[msg.ProfileID] {
			unanswered = append(unanswered, msg)
		}
	}

	return unanswered, nil
}
