package repository

import (
	"context"
	usermodels "project_real_state/models/user"
)

// UserRepository defines persistence operations for users, agents, buyer contact requests,
// and property-level leads / interest scoring.
type UserRepository interface {
	CreateUser(ctx context.Context, user usermodels.User) (uint, error)
	CreateAgent(ctx context.Context, agent usermodels.Agent) (uint, error)
	GetUserByID(ctx context.Context, userID uint) (*usermodels.User, error)
	GetUserByEmail(ctx context.Context, email string) (*usermodels.User, error)
	GetAgentByUserID(ctx context.Context, userID uint) (*usermodels.Agent, error)
	IsAgent(ctx context.Context, userID uint) (bool, error)

	// Lead & interest management
	RecordPropertyView(ctx context.Context, userID, propertyID, agentID uint, sourceLead string) (*usermodels.Lead, error)
	CreateContactRequest(ctx context.Context, req usermodels.ContactRequest, sourceLead string) (*usermodels.Lead, uint, error)
	GetLeadsByAgent(ctx context.Context, agentID uint, propertyID uint) ([]usermodels.LeadDetail, error)
	GetPropertyInterestSummary(ctx context.Context, agentID uint, propertyID uint) (*usermodels.PropertyInterestSummary, error)
}
