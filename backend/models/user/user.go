package models

import "time"

// User represents a registered account in the users table.
type User struct {
	UserID         uint      `json:"user_id"`
	HashedPassword string    `json:"-"`
	FirstName      string    `json:"first_name"`
	LastName       string    `json:"last_name"`
	Phone          string    `json:"phone"`
	Email          string    `json:"email"`
	CreatedAt      time.Time `json:"created_at"`
	IsActive       bool      `json:"is_active"`
}

// Agent extends User via a 1:1 foreign key in the agents table.
type Agent struct {
	User
	LicenseNumber string `json:"license_number"`
	Type          string `json:"type"`
}

// Lead tracks a user's interest in an agent's property based on views/clicks and contact requests.
type Lead struct {
	LeadID        uint      `json:"lead_id"`
	UserID        uint      `json:"user_id"`
	PropertyID    uint      `json:"property_id"`
	AgentID       uint      `json:"agent_id"`
	SourceLead    string    `json:"source_lead"`
	ViewsCount    int       `json:"views_count"`
	ContactCount  int       `json:"contact_count"`
	InterestLevel float32   `json:"interest_level"`
	LastMessage   string    `json:"last_message"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// LeadDetail enriches a Lead with the requesting user's profile and property name for agent management.
type LeadDetail struct {
	Lead
	PropertyName string `json:"property_name"`
	UserName     string `json:"user_name"`
	UserEmail    string `json:"user_email"`
	UserPhone    string `json:"user_phone"`
	InterestTier string `json:"interest_tier"` // "Bajo", "Medio", "Alto"
}

// PropertyInterestSummary aggregates views/clicks and contact requests for an agent's property.
type PropertyInterestSummary struct {
	PropertyID           uint    `json:"property_id"`
	UniqueInterestedUser int     `json:"unique_interested_users"`
	TotalViews           int     `json:"total_views"`
	TotalContactRequests int     `json:"total_contact_requests"`
	AverageInterest      float32 `json:"average_interest"`
}

// AuthAccount is the authenticated user payload returned to the frontend.
type AuthAccount struct {
	UserID        uint      `json:"user_id"`
	FirstName     string    `json:"first_name"`
	LastName      string    `json:"last_name"`
	Phone         string    `json:"phone"`
	Email         string    `json:"email"`
	CreatedAt     time.Time `json:"created_at"`
	IsActive      bool      `json:"is_active"`
	Role          string    `json:"role"` // "user" or "agent"
	LicenseNumber string    `json:"license_number,omitempty"`
	Type          string    `json:"type,omitempty"`
}

// PublicAgentInfo exposes non-sensitive agent profile fields on property listings.
type PublicAgentInfo struct {
	UserID        uint   `json:"user_id"`
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	Phone         string `json:"phone"`
	Email         string `json:"email"`
	LicenseNumber string `json:"license_number"`
	Type          string `json:"type"`
}

// ContactRequest stores a buyer inquiry / visit request sent by a regular user to a property's agent.
type ContactRequest struct {
	ID         uint      `json:"id"`
	PropertyID uint      `json:"property_id"`
	UserID     uint      `json:"user_id"`
	AgentID    uint      `json:"agent_id"`
	Message    string    `json:"message"`
	CreatedAt  time.Time `json:"created_at"`
}

// CalculateInterestLevel computes a 0..100 interest score from property views/clicks and contact requests.
// Views/clicks establish baseline interest (up to 45); submitting a contact/visit request elevates it strongly (up to 100).
func CalculateInterestLevel(viewsCount, contactCount int) float32 {
	var score float32

	if viewsCount > 0 {
		viewScore := float32(20 + (viewsCount-1)*10)
		if viewScore > 45 {
			viewScore = 45
		}
		score += viewScore
	}

	if contactCount > 0 {
		contactScore := float32(55 + (contactCount-1)*10)
		if contactScore > 75 {
			contactScore = 75
		}
		score += contactScore
	}

	if score > 100 {
		return 100
	}
	return score
}

// ClassifyInterestTier maps a numeric interest_level into a readable Spanish tier label.
func ClassifyInterestTier(level float32) string {
	switch {
	case level >= 75:
		return "Alto"
	case level >= 35:
		return "Medio"
	default:
		return "Bajo"
	}
}
