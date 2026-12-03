package controllers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	propertyv1 "project_real_state/contracts/gen/property/v1"
	propmodels "project_real_state/models/property"
	usermodels "project_real_state/models/user"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type mockUserRepo struct {
	users           map[uint]usermodels.User
	agents          map[uint]usermodels.Agent
	leads           map[[2]uint]*usermodels.Lead
	contactRequests []usermodels.ContactRequest
	nextID          uint
	nextLeadID      uint
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{
		users:      make(map[uint]usermodels.User),
		agents:     make(map[uint]usermodels.Agent),
		leads:      make(map[[2]uint]*usermodels.Lead),
		nextID:     1,
		nextLeadID: 1,
	}
}

func (m *mockUserRepo) CreateUser(_ context.Context, user usermodels.User) (uint, error) {
	id := m.nextID
	m.nextID++
	user.UserID = id
	user.CreatedAt = time.Now()
	m.users[id] = user
	return id, nil
}

func (m *mockUserRepo) CreateAgent(_ context.Context, agent usermodels.Agent) (uint, error) {
	id := m.nextID
	m.nextID++
	agent.UserID = id
	agent.CreatedAt = time.Now()
	m.users[id] = agent.User
	m.agents[id] = agent
	return id, nil
}

func (m *mockUserRepo) GetUserByID(_ context.Context, userID uint) (*usermodels.User, error) {
	u, ok := m.users[userID]
	if !ok {
		return nil, nil
	}
	return &u, nil
}

func (m *mockUserRepo) GetUserByEmail(_ context.Context, email string) (*usermodels.User, error) {
	for _, u := range m.users {
		if u.Email == email {
			copyU := u
			return &copyU, nil
		}
	}
	return nil, nil
}

func (m *mockUserRepo) GetAgentByUserID(_ context.Context, userID uint) (*usermodels.Agent, error) {
	ag, ok := m.agents[userID]
	if !ok {
		return nil, nil
	}
	return &ag, nil
}

func (m *mockUserRepo) IsAgent(_ context.Context, userID uint) (bool, error) {
	ag, ok := m.agents[userID]
	return ok && ag.IsActive, nil
}

func (m *mockUserRepo) upsertLead(userID, propertyID, agentID uint, sourceLead string, addViews, addContacts int, msg string) *usermodels.Lead {
	key := [2]uint{userID, propertyID}
	lead, exists := m.leads[key]
	if !exists {
		lead = &usermodels.Lead{
			LeadID:     m.nextLeadID,
			UserID:     userID,
			PropertyID: propertyID,
			AgentID:    agentID,
			CreatedAt:  time.Now(),
		}
		m.nextLeadID++
		m.leads[key] = lead
	}
	lead.ViewsCount += addViews
	lead.ContactCount += addContacts
	lead.SourceLead = sourceLead
	lead.InterestLevel = usermodels.CalculateInterestLevel(lead.ViewsCount, lead.ContactCount)
	if msg != "" {
		lead.LastMessage = msg
	}
	lead.UpdatedAt = time.Now()
	copyLead := *lead
	return &copyLead
}

func (m *mockUserRepo) RecordPropertyView(_ context.Context, userID, propertyID, agentID uint, sourceLead string) (*usermodels.Lead, error) {
	return m.upsertLead(userID, propertyID, agentID, sourceLead, 1, 0, ""), nil
}

func (m *mockUserRepo) CreateContactRequest(_ context.Context, req usermodels.ContactRequest, sourceLead string) (*usermodels.Lead, uint, error) {
	req.ID = uint(len(m.contactRequests) + 1)
	m.contactRequests = append(m.contactRequests, req)
	lead := m.upsertLead(req.UserID, req.PropertyID, req.AgentID, sourceLead, 0, 1, req.Message)
	return lead, req.ID, nil
}

func (m *mockUserRepo) GetLeadsByAgent(_ context.Context, agentID uint, propertyID uint) ([]usermodels.LeadDetail, error) {
	var out []usermodels.LeadDetail
	for _, lead := range m.leads {
		if lead.AgentID != agentID {
			continue
		}
		if propertyID > 0 && lead.PropertyID != propertyID {
			continue
		}
		u := m.users[lead.UserID]
		out = append(out, usermodels.LeadDetail{
			Lead:         *lead,
			UserName:     u.FirstName + " " + u.LastName,
			UserEmail:    u.Email,
			UserPhone:    u.Phone,
			InterestTier: usermodels.ClassifyInterestTier(lead.InterestLevel),
		})
	}
	return out, nil
}

func (m *mockUserRepo) GetPropertyInterestSummary(_ context.Context, agentID uint, propertyID uint) (*usermodels.PropertyInterestSummary, error) {
	summary := &usermodels.PropertyInterestSummary{PropertyID: propertyID}
	var sumInterest float32
	for _, lead := range m.leads {
		if lead.AgentID == agentID && lead.PropertyID == propertyID {
			summary.UniqueInterestedUser++
			summary.TotalViews += lead.ViewsCount
			summary.TotalContactRequests += lead.ContactCount
			sumInterest += lead.InterestLevel
		}
	}
	if summary.UniqueInterestedUser > 0 {
		summary.AverageInterest = sumInterest / float32(summary.UniqueInterestedUser)
	}
	return summary, nil
}

type mockPropRepo struct {
	props map[uint]propmodels.Property
}

func (m *mockPropRepo) Add(_ context.Context, prop propmodels.Property) (uint, error) {
	id := uint(len(m.props) + 1)
	prop.ID = id
	m.props[id] = prop
	return id, nil
}

func (m *mockPropRepo) GetByID(_ context.Context, id uint) (*propmodels.Property, error) {
	p, ok := m.props[id]
	if !ok {
		return nil, nil
	}
	return &p, nil
}

func (m *mockPropRepo) GetAll(_ context.Context) ([]propmodels.Property, error) {
	out := make([]propmodels.Property, 0, len(m.props))
	for _, p := range m.props {
		out = append(out, p)
	}
	return out, nil
}

func (m *mockPropRepo) ListPaginated(_ context.Context, _ propmodels.PropertyListFilter) (propmodels.PaginatedProperties, error) {
	reutrn propmodels.PaginatedProperties {}, nil
} 

func (m *mockPropRepo) GetZones(_ context.Context) ([]string, error) {
	return []string {}, nil
}

func (m *mockPropRepo) Update(_ context.Context, prop propmodels.Property) error {
	m.props[prop.ID] = prop
	return nil
}

func (m *mockPropRepo) Delete(_ context.Context, id uint) error {
	delete(m.props, id)
	return nil
}

func TestUserAgentAndLeadInterestFlow(t *testing.T) {
	userRepo := newMockUserRepo()
	propRepo := &mockPropRepo{props: make(map[uint]propmodels.Property)}
	authHandler := NewAuthHandler(userRepo, propRepo)
	propHandler := NewPropertyHandler(propRepo)

	// 1. Register an agent
	agentBody, _ := json.Marshal(map[string]any{
		"first_name":     "Carlos",
		"last_name":      "Mendoza",
		"phone":          "+51 987654321",
		"email":          "carlos@kairostate.com",
		"password":       "agente123",
		"role":           "agent",
		"license_number": "KS-999001",
		"type":           "Senior",
	})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(agentBody))
	authHandler.HandleRegister(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for agent register, got %d: %s", rec.Code, rec.Body.String())
	}
	var agentAuth authResponse
	_ = json.NewDecoder(rec.Body).Decode(&agentAuth)

	// 2. Register a regular user
	userBody, _ := json.Marshal(map[string]any{
		"first_name": "Ana",
		"last_name":  "Torres",
		"phone":      "+51 912345678",
		"email":      "ana@kairostate.com",
		"password":   "usuario123",
		"role":       "user",
	})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(userBody))
	authHandler.HandleRegister(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for user register, got %d: %s", rec.Code, rec.Body.String())
	}
	var userAuth authResponse
	_ = json.NewDecoder(rec.Body).Decode(&userAuth)

	// 3. Regular user cannot create a property (PermissionDenied)
	userCtx := context.WithValue(context.Background(), "userID", userAuth.Account.UserID)
	_, err := propHandler.AddProperty(userCtx, &propertyv1.AddPropertyRequest{
		Property: &propertyv1.Property{Name: "Casa Test", Address: "Av 1", PriceCents: 10000000},
	})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("expected PermissionDenied for regular user creating property, got %v", err)
	}

	// 4. Agent creates a property
	agentCtx := context.WithValue(context.Background(), "agentID", agentAuth.Account.UserID)
	createdProp, err := propHandler.AddProperty(agentCtx, &propertyv1.AddPropertyRequest{
		Property: &propertyv1.Property{Name: "Casa Miraflores", Address: "Av Larco 123", PriceCents: 25000000},
	})
	if err != nil || createdProp.GetProperty().GetId() == 0 {
		t.Fatalf("expected agent to create property, got err=%v", err)
	}
	propID := createdProp.GetProperty().GetId()

	// 5. Regular user views/clicks the property -> creates Lead with baseline interest_level
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/properties/"+strconv.FormatUint(propID, 10)+"/view", nil)
	req.Header.Set("Authorization", "Bearer "+userAuth.Token)
	authHandler.HandleRecordPropertyView(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for property view tracking, got %d: %s", rec.Code, rec.Body.String())
	}

	// 6. Regular user submits a contact/visit request -> elevates interest_level and records source_lead & user_id
	contactBody, _ := json.Marshal(map[string]any{
		"property_id": propID,
		"message":     "Me gustaría visitar la casa este sábado.",
	})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/contact-requests", bytes.NewReader(contactBody))
	req.Header.Set("Authorization", "Bearer "+userAuth.Token)
	authHandler.HandleCreateContactRequest(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for user contact request, got %d: %s", rec.Code, rec.Body.String())
	}

	// 7. Agent cannot submit buyer contact request (403 Forbidden)
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/contact-requests", bytes.NewReader(contactBody))
	req.Header.Set("Authorization", "Bearer "+agentAuth.Token)
	authHandler.HandleCreateContactRequest(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for agent contact request, got %d: %s", rec.Code, rec.Body.String())
	}

	// 8. Agent queries their leads & summary for this property
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/agent/leads?property_id="+strconv.FormatUint(propID, 10), nil)
	req.Header.Set("Authorization", "Bearer "+agentAuth.Token)
	authHandler.HandleGetAgentLeads(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for agent leads, got %d: %s", rec.Code, rec.Body.String())
	}
	var leadsResp struct {
		Leads   []usermodels.LeadDetail            `json:"leads"`
		Summary usermodels.PropertyInterestSummary `json:"summary"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&leadsResp); err != nil {
		t.Fatalf("failed decoding agent leads response: %v", err)
	}
	if len(leadsResp.Leads) != 1 {
		t.Fatalf("expected 1 lead, got %d", len(leadsResp.Leads))
	}
	lead := leadsResp.Leads[0]
	if lead.UserID != userAuth.Account.UserID {
		t.Fatalf("expected lead.UserID=%d, got %d", userAuth.Account.UserID, lead.UserID)
	}
	if !strings.Contains(lead.SourceLead, "ana@kairostate.com") {
		t.Fatalf("expected source_lead to contain user info, got %q", lead.SourceLead)
	}
	if lead.ViewsCount != 1 || lead.ContactCount != 1 || lead.InterestLevel < 75 || lead.InterestTier != "Alto" {
		t.Fatalf("unexpected lead metrics: views=%d contacts=%d level=%v tier=%s", lead.ViewsCount, lead.ContactCount, lead.InterestLevel, lead.InterestTier)
	}
	if leadsResp.Summary.TotalViews != 1 || leadsResp.Summary.TotalContactRequests != 1 {
		t.Fatalf("unexpected interest summary: %+v", leadsResp.Summary)
	}

	// 9. Regular user cannot access /api/agent/leads (403 Forbidden)
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/agent/leads", nil)
	req.Header.Set("Authorization", "Bearer "+userAuth.Token)
	authHandler.HandleGetAgentLeads(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for regular user accessing agent leads, got %d", rec.Code)
	}
}
