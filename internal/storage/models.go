// Package storage provides data models.
package storage

import "time"

// Profile represents a LinkedIn profile.
type Profile struct {
	ID             int64
	URL            string
	LinkedInID     string
	LinkedInURL    string
	ProfileID      string
	Name           string
	FirstName      string
	LastName       string
	Headline       string
	Title          string
	Company        string
	Location       string
	Notes          string
	ConnectionSent bool
	DiscoveredAt   time.Time
	UpdatedAt      time.Time
	CreatedAt      time.Time
}

// ConnectionRequestStatus represents the status of a connection request.
type ConnectionRequestStatus string

const (
	StatusPending   ConnectionRequestStatus = "pending"
	StatusAccepted  ConnectionRequestStatus = "accepted"
	StatusDeclined  ConnectionRequestStatus = "declined"
	StatusWithdrawn ConnectionRequestStatus = "withdrawn"
)

// ConnectionRequest represents a connection request.
type ConnectionRequest struct {
	ID          int64
	ProfileID   string
	Status      ConnectionRequestStatus
	HasNote     bool
	Note        string
	NoteContent string
	SentAt      time.Time
	AcceptedAt  time.Time
	WithdrawnAt time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Message represents a message sent or received.
type Message struct {
	ID        int64
	ProfileID string
	Direction string
	Content   string
	IsInbound bool
	IsRead    bool
	SentAt    time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}
