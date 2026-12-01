package usermethods

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	usermodels "project_real_state/models/user"
	"project_real_state/repository"
)

var (
	ErrDuplicateEmail   = errors.New("email is already registered")
	ErrDuplicateLicense = errors.New("license number is already registered")
)

var _ repository.UserRepository = (*UserAdapter)(nil)

// UserAdapter implements UserRepository backed by MariaDB/MySQL.
type UserAdapter struct {
	database *sql.DB
}

// NewUserAdapter constructs a SQL-backed UserRepository adapter.
func NewUserAdapter(db *sql.DB) *UserAdapter {
	return &UserAdapter{database: db}
}

func classifyDuplicateErr(err error) error {
	if err == nil {
		return nil
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "duplicate entry") {
		if strings.Contains(msg, "license_number") {
			return ErrDuplicateLicense
		}
		if strings.Contains(msg, "email") {
			return ErrDuplicateEmail
		}
	}
	return err
}

// CreateUser inserts a regular user record into the users table and returns user_id.
func (a *UserAdapter) CreateUser(ctx context.Context, user usermodels.User) (uint, error) {
	query := `
		INSERT INTO users (hashed_password, first_name, last_name, phone, email, is_active)
		VALUES (?, ?, ?, ?, ?, ?)
	`
	res, err := a.database.ExecContext(
		ctx,
		query,
		user.HashedPassword,
		user.FirstName,
		user.LastName,
		user.Phone,
		strings.ToLower(strings.TrimSpace(user.Email)),
		user.IsActive,
	)
	if err != nil {
		return 0, fmt.Errorf("error creating user: %w", classifyDuplicateErr(err))
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

// CreateAgent inserts a user and its corresponding agent row inside a single transaction.
func (a *UserAdapter) CreateAgent(ctx context.Context, agent usermodels.Agent) (uint, error) {
	tx, err := a.database.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("error starting agent transaction: %w", err)
	}
	defer tx.Rollback()

	userRes, err := tx.ExecContext(
		ctx,
		`INSERT INTO users (hashed_password, first_name, last_name, phone, email, is_active)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		agent.HashedPassword,
		agent.FirstName,
		agent.LastName,
		agent.Phone,
		strings.ToLower(strings.TrimSpace(agent.Email)),
		agent.IsActive,
	)
	if err != nil {
		return 0, fmt.Errorf("error creating agent user row: %w", classifyDuplicateErr(err))
	}

	userID, err := userRes.LastInsertId()
	if err != nil {
		return 0, err
	}

	agentType := strings.TrimSpace(agent.Type)
	if agentType == "" {
		agentType = "Independiente"
	}

	_, err = tx.ExecContext(
		ctx,
		`INSERT INTO agents (user_id, license_number, type) VALUES (?, ?, ?)`,
		userID,
		strings.TrimSpace(agent.LicenseNumber),
		agentType,
	)
	if err != nil {
		return 0, fmt.Errorf("error creating agent profile row: %w", classifyDuplicateErr(err))
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("error committing agent transaction: %w", err)
	}

	return uint(userID), nil
}

// GetUserByID fetches a user by primary key user_id.
func (a *UserAdapter) GetUserByID(ctx context.Context, userID uint) (*usermodels.User, error) {
	query := `
		SELECT user_id, hashed_password, first_name, last_name, COALESCE(phone, ''), email, created_at, is_active
		FROM users
		WHERE user_id = ?
	`
	var u usermodels.User
	err := a.database.QueryRowContext(ctx, query, userID).Scan(
		&u.UserID,
		&u.HashedPassword,
		&u.FirstName,
		&u.LastName,
		&u.Phone,
		&u.Email,
		&u.CreatedAt,
		&u.IsActive,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("error querying user by id: %w", err)
	}
	return &u, nil
}

// GetUserByEmail fetches a user by normalized email address.
func (a *UserAdapter) GetUserByEmail(ctx context.Context, email string) (*usermodels.User, error) {
	query := `
		SELECT user_id, hashed_password, first_name, last_name, COALESCE(phone, ''), email, created_at, is_active
		FROM users
		WHERE email = ?
	`
	var u usermodels.User
	err := a.database.QueryRowContext(ctx, query, strings.ToLower(strings.TrimSpace(email))).Scan(
		&u.UserID,
		&u.HashedPassword,
		&u.FirstName,
		&u.LastName,
		&u.Phone,
		&u.Email,
		&u.CreatedAt,
		&u.IsActive,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("error querying user by email: %w", err)
	}
	return &u, nil
}

// GetAgentByUserID fetches a joined User + Agent record by user_id.
func (a *UserAdapter) GetAgentByUserID(ctx context.Context, userID uint) (*usermodels.Agent, error) {
	query := `
		SELECT
			u.user_id, u.hashed_password, u.first_name, u.last_name, COALESCE(u.phone, ''),
			u.email, u.created_at, u.is_active,
			ag.license_number, ag.type
		FROM users u
		INNER JOIN agents ag ON ag.user_id = u.user_id
		WHERE u.user_id = ?
	`
	var ag usermodels.Agent
	err := a.database.QueryRowContext(ctx, query, userID).Scan(
		&ag.UserID,
		&ag.HashedPassword,
		&ag.FirstName,
		&ag.LastName,
		&ag.Phone,
		&ag.Email,
		&ag.CreatedAt,
		&ag.IsActive,
		&ag.LicenseNumber,
		&ag.Type,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("error querying agent by user_id: %w", err)
	}
	return &ag, nil
}

// IsAgent returns true if userID has an active agent profile in the agents table.
func (a *UserAdapter) IsAgent(ctx context.Context, userID uint) (bool, error) {
	var exists int
	err := a.database.QueryRowContext(ctx, `
		SELECT 1
		FROM agents ag
		INNER JOIN users u ON u.user_id = ag.user_id
		WHERE ag.user_id = ? AND u.is_active = TRUE
		LIMIT 1
	`, userID).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("error checking agent status: %w", err)
	}
	return true, nil
}

// upsertLeadTx creates or updates a Lead row inside an active SQL transaction and recalculates interest_level.
func (a *UserAdapter) upsertLeadTx(
	ctx context.Context,
	tx *sql.Tx,
	userID, propertyID, agentID uint,
	sourceLead string,
	addViews, addContacts int,
	message string,
) (*usermodels.Lead, error) {
	var lead usermodels.Lead
	var lastMsg sql.NullString

	err := tx.QueryRowContext(ctx, `
		SELECT lead_id, user_id, property_id, agent_id, source_lead, views_count, contact_count, interest_level, last_message, created_at, updated_at
		FROM leads
		WHERE user_id = ? AND property_id = ?
		FOR UPDATE
	`, userID, propertyID).Scan(
		&lead.LeadID,
		&lead.UserID,
		&lead.PropertyID,
		&lead.AgentID,
		&lead.SourceLead,
		&lead.ViewsCount,
		&lead.ContactCount,
		&lead.InterestLevel,
		&lastMsg,
		&lead.CreatedAt,
		&lead.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		views := addViews
		contacts := addContacts
		interest := usermodels.CalculateInterestLevel(views, contacts)

		res, insErr := tx.ExecContext(ctx, `
			INSERT INTO leads (user_id, property_id, agent_id, source_lead, views_count, contact_count, interest_level, last_message)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`, userID, propertyID, agentID, sourceLead, views, contacts, interest, message)
		if insErr != nil {
			return nil, fmt.Errorf("error inserting lead: %w", insErr)
		}
		id, _ := res.LastInsertId()
		return &usermodels.Lead{
			LeadID:        uint(id),
			UserID:        userID,
			PropertyID:    propertyID,
			AgentID:       agentID,
			SourceLead:    sourceLead,
			ViewsCount:    views,
			ContactCount:  contacts,
			InterestLevel: interest,
			LastMessage:   message,
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("error querying existing lead: %w", err)
	}

	lead.ViewsCount += addViews
	lead.ContactCount += addContacts
	lead.InterestLevel = usermodels.CalculateInterestLevel(lead.ViewsCount, lead.ContactCount)
	if strings.TrimSpace(sourceLead) != "" {
		lead.SourceLead = sourceLead
	}
	if strings.TrimSpace(message) != "" {
		lead.LastMessage = message
	} else if lastMsg.Valid {
		lead.LastMessage = lastMsg.String
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE leads
		SET source_lead = ?, views_count = ?, contact_count = ?, interest_level = ?, last_message = ?
		WHERE lead_id = ?
	`, lead.SourceLead, lead.ViewsCount, lead.ContactCount, lead.InterestLevel, lead.LastMessage, lead.LeadID)
	if err != nil {
		return nil, fmt.Errorf("error updating lead: %w", err)
	}

	return &lead, nil
}

// RecordPropertyView registers a regular user's view/click on a property and updates their Lead interest_level.
func (a *UserAdapter) RecordPropertyView(
	ctx context.Context,
	userID, propertyID, agentID uint,
	sourceLead string,
) (*usermodels.Lead, error) {
	tx, err := a.database.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("error starting view lead transaction: %w", err)
	}
	defer tx.Rollback()

	lead, err := a.upsertLeadTx(ctx, tx, userID, propertyID, agentID, sourceLead, 1, 0, "")
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("error committing view lead transaction: %w", err)
	}
	return lead, nil
}

// CreateContactRequest persists a visit/contact request and updates the user's Lead interest_level in a transaction.
func (a *UserAdapter) CreateContactRequest(
	ctx context.Context,
	req usermodels.ContactRequest,
	sourceLead string,
) (*usermodels.Lead, uint, error) {
	tx, err := a.database.BeginTx(ctx, nil)
	if err != nil {
		return nil, 0, fmt.Errorf("error starting contact request transaction: %w", err)
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(
		ctx,
		`INSERT INTO contact_requests (property_id, user_id, agent_id, message) VALUES (?, ?, ?, ?)`,
		req.PropertyID,
		req.UserID,
		req.AgentID,
		req.Message,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("error creating contact request: %w", err)
	}
	contactID, err := res.LastInsertId()
	if err != nil {
		return nil, 0, err
	}

	lead, err := a.upsertLeadTx(ctx, tx, req.UserID, req.PropertyID, req.AgentID, sourceLead, 0, 1, req.Message)
	if err != nil {
		return nil, 0, err
	}

	if err := tx.Commit(); err != nil {
		return nil, 0, fmt.Errorf("error committing contact request transaction: %w", err)
	}

	return lead, uint(contactID), nil
}

// GetLeadsByAgent lists all leads for an agent (optionally filtered by propertyID), sorted by highest interest_level.
func (a *UserAdapter) GetLeadsByAgent(ctx context.Context, agentID uint, propertyID uint) ([]usermodels.LeadDetail, error) {
	baseQuery := `
		SELECT
			l.lead_id, l.user_id, l.property_id, l.agent_id, l.source_lead,
			l.views_count, l.contact_count, l.interest_level, COALESCE(l.last_message, ''),
			l.created_at, l.updated_at,
			p.name,
			CONCAT(u.first_name, ' ', u.last_name),
			u.email,
			COALESCE(u.phone, '')
		FROM leads l
		INNER JOIN properties p ON p.id = l.property_id
		INNER JOIN users u ON u.user_id = l.user_id
		WHERE l.agent_id = ?
	`
	args := []any{agentID}
	if propertyID > 0 {
		baseQuery += ` AND l.property_id = ?`
		args = append(args, propertyID)
	}
	baseQuery += ` ORDER BY l.interest_level DESC, l.updated_at DESC`

	rows, err := a.database.QueryContext(ctx, baseQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("error querying agent leads: %w", err)
	}
	defer rows.Close()

	leads := make([]usermodels.LeadDetail, 0)
	for rows.Next() {
		var item usermodels.LeadDetail
		if err := rows.Scan(
			&item.LeadID,
			&item.UserID,
			&item.PropertyID,
			&item.AgentID,
			&item.SourceLead,
			&item.ViewsCount,
			&item.ContactCount,
			&item.InterestLevel,
			&item.LastMessage,
			&item.CreatedAt,
			&item.UpdatedAt,
			&item.PropertyName,
			&item.UserName,
			&item.UserEmail,
			&item.UserPhone,
		); err != nil {
			return nil, err
		}
		item.InterestTier = usermodels.ClassifyInterestTier(item.InterestLevel)
		leads = append(leads, item)
	}
	return leads, rows.Err()
}

// GetPropertyInterestSummary aggregates views/clicks and contact requests for an agent's property.
func (a *UserAdapter) GetPropertyInterestSummary(
	ctx context.Context,
	agentID uint,
	propertyID uint,
) (*usermodels.PropertyInterestSummary, error) {
	query := `
		SELECT
			COUNT(*) AS unique_users,
			COALESCE(SUM(views_count), 0) AS total_views,
			COALESCE(SUM(contact_count), 0) AS total_contacts,
			COALESCE(AVG(interest_level), 0) AS avg_interest
		FROM leads
		WHERE agent_id = ? AND property_id = ?
	`
	summary := &usermodels.PropertyInterestSummary{
		PropertyID: propertyID,
	}
	if err := a.database.QueryRowContext(ctx, query, agentID, propertyID).Scan(
		&summary.UniqueInterestedUser,
		&summary.TotalViews,
		&summary.TotalContactRequests,
		&summary.AverageInterest,
	); err != nil {
		return nil, fmt.Errorf("error aggregating property interest summary: %w", err)
	}
	return summary, nil
}
