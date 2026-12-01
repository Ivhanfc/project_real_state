package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"project_real_state/auth"
	usermethods "project_real_state/external/mysql/user_methods"
	usermodels "project_real_state/models/user"
	"project_real_state/repository"
)

// AuthHandler serves REST endpoints for user/agent registration, login, session lookup,
// public agent profiles, property view/click tracking, buyer contact requests, and agent lead management.
type AuthHandler struct {
	userRepo     repository.UserRepository
	propertyRepo repository.PropertyRepository
}

// NewAuthHandler constructs an AuthHandler backed by user and property repositories.
func NewAuthHandler(userRepo repository.UserRepository, propertyRepo repository.PropertyRepository) *AuthHandler {
	return &AuthHandler{
		userRepo:     userRepo,
		propertyRepo: propertyRepo,
	}
}

type registerRequest struct {
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	Phone         string `json:"phone"`
	Email         string `json:"email"`
	Password      string `json:"password"`
	Role          string `json:"role"` // "user" (default) or "agent"
	LicenseNumber string `json:"license_number"`
	Type          string `json:"type"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type contactRequestPayload struct {
	PropertyID uint   `json:"property_id"`
	Message    string `json:"message"`
}

type authResponse struct {
	Token   string                 `json:"token"`
	Account usermodels.AuthAccount `json:"account"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func extractBearerToken(r *http.Request) string {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(header) > 7 && strings.EqualFold(header[:7], "Bearer ") {
		return strings.TrimSpace(header[7:])
	}
	return ""
}

// formatSourceLead builds the source_lead descriptor containing the requesting user's real contact data and trigger origin.
func formatSourceLead(user *usermodels.User, origin string) string {
	fullName := strings.TrimSpace(user.FirstName + " " + user.LastName)
	parts := []string{}
	if fullName != "" {
		parts = append(parts, fullName)
	}
	if user.Email != "" {
		parts = append(parts, user.Email)
	}
	if strings.TrimSpace(user.Phone) != "" {
		parts = append(parts, strings.TrimSpace(user.Phone))
	}
	return fmt.Sprintf("%s [%s]", strings.Join(parts, " | "), origin)
}

func (h *AuthHandler) buildAuthAccount(ctx context.Context, user *usermodels.User) (*usermodels.AuthAccount, error) {
	agent, err := h.userRepo.GetAgentByUserID(ctx, user.UserID)
	if err != nil {
		return nil, err
	}

	account := &usermodels.AuthAccount{
		UserID:    user.UserID,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Phone:     user.Phone,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		IsActive:  user.IsActive,
		Role:      "user",
	}

	if agent != nil {
		account.Role = "agent"
		account.LicenseNumber = agent.LicenseNumber
		account.Type = agent.Type
	}

	return account, nil
}

// HandleRegister creates either a regular user or an agent (user + agents row) and returns a JWT.
func (h *AuthHandler) HandleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName = strings.TrimSpace(req.LastName)
	req.Phone = strings.TrimSpace(req.Phone)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Role = strings.ToLower(strings.TrimSpace(req.Role))
	if req.Role == "" {
		req.Role = "user"
	}

	if req.FirstName == "" || req.LastName == "" || req.Email == "" || !strings.Contains(req.Email, "@") {
		writeError(w, http.StatusBadRequest, "first_name, last_name, and a valid email are required")
		return
	}
	if len(req.Password) < 6 {
		writeError(w, http.StatusBadRequest, "password must be at least 6 characters")
		return
	}
	if req.Role != "user" && req.Role != "agent" {
		writeError(w, http.StatusBadRequest, "role must be 'user' or 'agent'")
		return
	}
	if req.Role == "agent" && strings.TrimSpace(req.LicenseNumber) == "" {
		writeError(w, http.StatusBadRequest, "license_number is required for agents")
		return
	}

	hashed, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	baseUser := usermodels.User{
		HashedPassword: hashed,
		FirstName:      req.FirstName,
		LastName:       req.LastName,
		Phone:          req.Phone,
		Email:          req.Email,
		IsActive:       true,
	}

	var newID uint
	if req.Role == "agent" {
		agentType := strings.TrimSpace(req.Type)
		if agentType == "" {
			agentType = "Independiente"
		}
		newID, err = h.userRepo.CreateAgent(r.Context(), usermodels.Agent{
			User:          baseUser,
			LicenseNumber: strings.TrimSpace(req.LicenseNumber),
			Type:          agentType,
		})
	} else {
		newID, err = h.userRepo.CreateUser(r.Context(), baseUser)
	}

	if err != nil {
		if errors.Is(err, usermethods.ErrDuplicateEmail) {
			writeError(w, http.StatusConflict, "Ya existe una cuenta registrada con ese correo")
			return
		}
		if errors.Is(err, usermethods.ErrDuplicateLicense) {
			writeError(w, http.StatusConflict, "Ese número de licencia ya está registrado")
			return
		}
		writeError(w, http.StatusInternalServerError, "no se pudo crear la cuenta")
		return
	}

	createdUser, err := h.userRepo.GetUserByID(r.Context(), newID)
	if err != nil || createdUser == nil {
		writeError(w, http.StatusInternalServerError, "failed loading newly created user")
		return
	}

	account, err := h.buildAuthAccount(r.Context(), createdUser)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed loading account role")
		return
	}

	token, err := auth.GenerateToken(account.UserID, account.Email, account.Role)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed generating auth token")
		return
	}

	writeJSON(w, http.StatusCreated, authResponse{
		Token:   token,
		Account: *account,
	})
}

// HandleLogin authenticates an existing user or agent by email and password.
func (h *AuthHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "Ingresa tu correo electrónico y contraseña")
		return
	}

	user, err := h.userRepo.GetUserByEmail(r.Context(), email)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed querying account")
		return
	}
	if user == nil || !auth.VerifyPassword(req.Password, user.HashedPassword) {
		writeError(w, http.StatusUnauthorized, "Correo o contraseña incorrectos")
		return
	}
	if !user.IsActive {
		writeError(w, http.StatusForbidden, "Esta cuenta está desactivada")
		return
	}

	account, err := h.buildAuthAccount(r.Context(), user)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed loading account profile")
		return
	}

	token, err := auth.GenerateToken(account.UserID, account.Email, account.Role)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed generating auth token")
		return
	}

	writeJSON(w, http.StatusOK, authResponse{
		Token:   token,
		Account: *account,
	})
}

// HandleMe returns the currently authenticated user's profile and role.
func (h *AuthHandler) HandleMe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	token := extractBearerToken(r)
	claims, err := auth.ParseToken(token)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid or expired session")
		return
	}

	user, err := h.userRepo.GetUserByID(r.Context(), claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed loading user")
		return
	}
	if user == nil || !user.IsActive {
		writeError(w, http.StatusUnauthorized, "account not found or inactive")
		return
	}

	account, err := h.buildAuthAccount(r.Context(), user)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed loading account profile")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"account": account})
}

// HandleGetAgent returns the real public profile of the agent who published a property.
func (h *AuthHandler) HandleGetAgent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/agents/")
	idStr = strings.Trim(idStr, "/")
	agentID, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || agentID == 0 {
		writeError(w, http.StatusBadRequest, "invalid agent id")
		return
	}

	agent, err := h.userRepo.GetAgentByUserID(r.Context(), uint(agentID))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed loading agent")
		return
	}
	if agent == nil {
		writeError(w, http.StatusNotFound, "agent not found")
		return
	}

	writeJSON(w, http.StatusOK, usermodels.PublicAgentInfo{
		UserID:        agent.UserID,
		FirstName:     agent.FirstName,
		LastName:      agent.LastName,
		Phone:         agent.Phone,
		Email:         agent.Email,
		LicenseNumber: agent.LicenseNumber,
		Type:          agent.Type,
	})
}

// HandleRecordPropertyView registers when a regular user views/clicks a property,
// creating or updating their Lead (user_id, source_lead, views_count, interest_level).
func (h *AuthHandler) HandleRecordPropertyView(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	token := extractBearerToken(r)
	claims, err := auth.ParseToken(token)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Debes iniciar sesión para registrar la vista")
		return
	}

	isAgent, err := h.userRepo.IsAgent(r.Context(), claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed verifying account role")
		return
	}
	// Only regular users generate buyer leads from viewing/clicking properties.
	if isAgent {
		writeJSON(w, http.StatusOK, map[string]any{"tracked": false})
		return
	}

	// Expected path: /api/properties/{id}/view
	trimmed := strings.TrimPrefix(r.URL.Path, "/api/properties/")
	trimmed = strings.TrimSuffix(trimmed, "/view")
	trimmed = strings.Trim(trimmed, "/")
	propID, err := strconv.ParseUint(trimmed, 10, 64)
	if err != nil || propID == 0 {
		writeError(w, http.StatusBadRequest, "invalid property id")
		return
	}

	prop, err := h.propertyRepo.GetByID(r.Context(), uint(propID))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed loading property")
		return
	}
	if prop == nil {
		writeError(w, http.StatusNotFound, "property not found")
		return
	}

	user, err := h.userRepo.GetUserByID(r.Context(), claims.UserID)
	if err != nil || user == nil {
		writeError(w, http.StatusUnauthorized, "user not found")
		return
	}

	sourceLead := formatSourceLead(user, "vista_propiedad")
	lead, err := h.userRepo.RecordPropertyView(r.Context(), user.UserID, prop.ID, prop.AgentID, sourceLead)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed recording property view lead")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"tracked":        true,
		"lead":           lead,
		"interest_tier":  usermodels.ClassifyInterestTier(lead.InterestLevel),
	})
}

// HandleCreateContactRequest allows a regular (non-agent) authenticated user to contact
// or request a visit with the agent selling a property, creating/updating the user's Lead
// with source_lead, user_id, and an elevated interest_level.
func (h *AuthHandler) HandleCreateContactRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	token := extractBearerToken(r)
	claims, err := auth.ParseToken(token)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Debes iniciar sesión para contactar al agente")
		return
	}

	isAgent, err := h.userRepo.IsAgent(r.Context(), claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed verifying account role")
		return
	}
	if isAgent {
		writeError(w, http.StatusForbidden, "Los agentes no solicitan visitas; esta acción es exclusiva para usuarios compradores")
		return
	}

	var payload contactRequestPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	if payload.PropertyID == 0 {
		writeError(w, http.StatusBadRequest, "property_id is required")
		return
	}

	prop, err := h.propertyRepo.GetByID(r.Context(), payload.PropertyID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed loading property")
		return
	}
	if prop == nil {
		writeError(w, http.StatusNotFound, "property not found")
		return
	}

	user, err := h.userRepo.GetUserByID(r.Context(), claims.UserID)
	if err != nil || user == nil {
		writeError(w, http.StatusUnauthorized, "user not found")
		return
	}

	msg := strings.TrimSpace(payload.Message)
	if msg == "" {
		msg = "Hola, estoy interesado en esta propiedad y me gustaría solicitar una visita."
	}

	sourceLead := formatSourceLead(user, "solicitud_contacto")
	lead, contactID, err := h.userRepo.CreateContactRequest(r.Context(), usermodels.ContactRequest{
		PropertyID: prop.ID,
		UserID:     user.UserID,
		AgentID:    prop.AgentID,
		Message:    msg,
	}, sourceLead)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "no se pudo registrar la solicitud de contacto")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id":             contactID,
		"property_id":    prop.ID,
		"user_id":        user.UserID,
		"agent_id":       prop.AgentID,
		"message":        msg,
		"lead":           lead,
		"interest_tier":  usermodels.ClassifyInterestTier(lead.InterestLevel),
	})
}

// HandleGetAgentLeads lets an authenticated agent view and manage their leads ranked by interest_level,
// plus optional per-property view/contact summary metrics (?property_id=X).
func (h *AuthHandler) HandleGetAgentLeads(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	token := extractBearerToken(r)
	claims, err := auth.ParseToken(token)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid or expired session")
		return
	}

	isAgent, err := h.userRepo.IsAgent(r.Context(), claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed verifying agent role")
		return
	}
	if !isAgent {
		writeError(w, http.StatusForbidden, "solo los agentes pueden consultar y gestionar leads")
		return
	}

	var propertyID uint
	if propParam := strings.TrimSpace(r.URL.Query().Get("property_id")); propParam != "" {
		parsed, err := strconv.ParseUint(propParam, 10, 64)
		if err != nil || parsed == 0 {
			writeError(w, http.StatusBadRequest, "invalid property_id parameter")
			return
		}
		propertyID = uint(parsed)
	}

	leads, err := h.userRepo.GetLeadsByAgent(r.Context(), claims.UserID, propertyID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed loading agent leads")
		return
	}

	resp := map[string]any{
		"leads": leads,
	}

	if propertyID > 0 {
		summary, err := h.userRepo.GetPropertyInterestSummary(r.Context(), claims.UserID, propertyID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed loading property interest summary")
			return
		}
		resp["summary"] = summary
	}

	writeJSON(w, http.StatusOK, resp)
}
