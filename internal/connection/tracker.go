// Package connection provides request tracking.
package connection

import (
	"time"

	"github.com/pankajraikar/autopilot/internal/storage"
)

// Tracker tracks connection request status.
type Tracker struct {
	storage *storage.SQLiteStorage
}

// NewTracker creates a new tracker.
func NewTracker(store *storage.SQLiteStorage) *Tracker {
	if store == nil {
		panic("storage cannot be nil")
	}
	return &Tracker{
		storage: store,
	}
}

// GetPendingRequests returns all pending connection requests.
func (t *Tracker) GetPendingRequests() ([]storage.ConnectionRequest, error) {
	return t.storage.GetConnectionRequestsByStatus("pending")
}

// GetAcceptedRequests returns all accepted connection requests.
func (t *Tracker) GetAcceptedRequests() ([]storage.ConnectionRequest, error) {
	return t.storage.GetConnectionRequestsByStatus("accepted")
}

// MarkAccepted marks a request as accepted.
func (t *Tracker) MarkAccepted(profileID string) error {
	request, err := t.storage.GetConnectionRequest(profileID)
	if err != nil {
		return err
	}

	request.Status = "accepted"
	request.UpdatedAt = time.Now()

	return t.storage.UpdateConnectionRequest(request)
}

// MarkRejected marks a request as rejected.
func (t *Tracker) MarkRejected(profileID string) error {
	request, err := t.storage.GetConnectionRequest(profileID)
	if err != nil {
		return err
	}

	request.Status = "rejected"
	request.UpdatedAt = time.Now()

	return t.storage.UpdateConnectionRequest(request)
}

// GetStats returns connection request statistics.
func (t *Tracker) GetStats() (Stats, error) {
	stats := Stats{}

	pending, err := t.storage.GetConnectionRequestsByStatus("pending")
	if err != nil {
		return Stats{}, err
	}
	stats.Pending = len(pending)

	accepted, err := t.storage.GetConnectionRequestsByStatus("accepted")
	if err != nil {
		return Stats{}, err
	}
	stats.Accepted = len(accepted)

	rejected, err := t.storage.GetConnectionRequestsByStatus("rejected")
	if err != nil {
		return Stats{}, err
	}
	stats.Rejected = len(rejected)

	stats.Total = stats.Pending + stats.Accepted + stats.Rejected

	if stats.Total > 0 {
		stats.AcceptanceRate = float64(stats.Accepted) / float64(stats.Total) * 100
	}

	return stats, nil
}

// Stats holds connection request statistics.
type Stats struct {
	Total          int
	Pending        int
	Accepted       int
	Rejected       int
	AcceptanceRate float64
}

// IsPendingRequest checks if a profile has a pending request.
func (t *Tracker) IsPendingRequest(profileID string) (bool, error) {
	request, err := t.storage.GetConnectionRequest(profileID)
	if err != nil {
		return false, err
	}
	return request.Status == "pending", nil
}

// HasExistingRequest checks if any request exists for a profile.
func (t *Tracker) HasExistingRequest(profileID string) (bool, error) {
	_, err := t.storage.GetConnectionRequest(profileID)
	if err != nil {
		return false, err
	}
	return true, nil
}
