package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/rs/zerolog"

	"github.com/conceptcodes/fragment-go/internal/models"
	"github.com/conceptcodes/fragment-go/internal/repository"
	"github.com/conceptcodes/fragment-go/views"
)

type SessionHandler struct {
	log         *zerolog.Logger
	sessionRepo repository.SessionRepository
}

func NewSessionHandler(
	log *zerolog.Logger,
	sessionRepo repository.SessionRepository,
) *SessionHandler {
	return &SessionHandler{
		log:         log,
		sessionRepo: sessionRepo,
	}
}

type CreateSessionRequest struct {
	Language    string `json:"language"`
	InitialCode string `json:"initial_code,omitempty"`
}

type CreateSessionResponse struct {
	SessionID string `json:"session_id"`
	ShareURL  string `json:"share_url"`
	ExpiresAt string `json:"expires_at"`
}

func (h *SessionHandler) CreateSession(w http.ResponseWriter, r *http.Request) {
	var req CreateSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	validLanguages := map[string]bool{
		"go":         true,
		"typescript": true,
		"javascript": true,
		"python":     true,
	}

	if !validLanguages[req.Language] {
		http.Error(w, "Invalid language", http.StatusBadRequest)
		return
	}

	sessionID := uuid.New().String()
	expiresAt := time.Now().Add(7 * 24 * time.Hour)

	starterCode := getStarterCode(req.Language)
	if req.InitialCode != "" {
		starterCode = req.InitialCode
	}

	session := models.Session{
		SessionID: sessionID,
		Language:  req.Language,
		Code:      starterCode,
		ExpiresAt: expiresAt,
		IsActive:  true,
	}

	if err := h.sessionRepo.Create(&session); err != nil {
		h.log.Error().Err(err).Msg("Failed to create session")
		http.Error(w, "Failed to create session", http.StatusInternalServerError)
		return
	}

	baseURL := getBaseURL(r)
	response := CreateSessionResponse{
		SessionID: sessionID,
		ShareURL:  fmt.Sprintf("%s/ide/%s", baseURL, sessionID),
		ExpiresAt: expiresAt.Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
	h.log.Info().Str("session_id", sessionID).Msg("Session created")
}

func (h *SessionHandler) GetSession(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID := vars["id"]

	if sessionID == "" {
		views.NotFound().Render(r.Context(), w)
		return
	}

	session, err := h.sessionRepo.FindBySessionID(sessionID)
	if err != nil {
		h.log.Error().Err(err).Str("session_id", sessionID).Msg("Session not found")
		views.SessionExpired().Render(r.Context(), w)
		return
	}

	if !session.IsActive {
		h.log.Error().Str("session_id", sessionID).Msg("Session not active")
		views.SessionExpired().Render(r.Context(), w)
		return
	}

	if time.Now().After(session.ExpiresAt) {
		h.log.Info().Str("session_id", sessionID).Msg("Session expired")
		views.SessionExpired().Render(r.Context(), w)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/ide/%s", session.SessionID), http.StatusSeeOther)
}

func getStarterCode(language string) string {
	starterCodes := map[string]string{
		"go": `package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}`,
		"typescript": `console.log("Hello, World!");`,
		"javascript": `console.log("Hello, World!");`,
		"python":     `print("Hello, World!")`,
	}
	return starterCodes[language]
}

func getBaseURL(r *http.Request) string {
	// Prefer the X-Forwarded-Proto header set by reverse proxies / Railway's
	// ingress layer, because r.TLS is always nil behind a TLS-terminating proxy.
	if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
		return fmt.Sprintf("%s://%s", proto, r.Host)
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s", scheme, r.Host)
}
