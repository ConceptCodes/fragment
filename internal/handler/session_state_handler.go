package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog"
	"gorm.io/gorm"

	"github.com/conceptcodes/fragment-go/internal/models"
	"github.com/conceptcodes/fragment-go/internal/repository"
)

type SessionStateHandler struct {
	log             *zerolog.Logger
	db              *gorm.DB
	sessionRepo     repository.SessionRepository
	codeVersionRepo repository.CodeVersionRepository
	terminalCmdRepo repository.TerminalCommandRepository
	fileTreeRepo    repository.FileTreeRepository
	ideStateRepo    repository.IDEStateRepository
}

func NewSessionStateHandler(log *zerolog.Logger, db *gorm.DB) *SessionStateHandler {
	return &SessionStateHandler{
		log:             log,
		db:              db,
		sessionRepo:     repository.NewSessionRepository(db),
		codeVersionRepo: repository.NewCodeVersionRepository(db),
		terminalCmdRepo: repository.NewTerminalCommandRepository(db),
		fileTreeRepo:    repository.NewFileTreeRepository(db),
		ideStateRepo:    repository.NewIDEStateRepository(db),
	}
}

// SessionStateResponse contains all session state for restoration
type SessionStateResponse struct {
	Session         *models.Session          `json:"session"`
	IDEState        *models.IDEState         `json:"ide_state"`
	TerminalHistory []models.TerminalCommand `json:"terminal_history"`
	FileTree        []models.FileTreeNode    `json:"file_tree"`
	ChatHistory     []models.ChatMessage     `json:"chat_history"`
	VersionHistory  []models.CodeVersion     `json:"version_history"`
}

// GetSessionState returns complete session state for restoration
func (h *SessionStateHandler) GetSessionState(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID := vars["id"]

	if sessionID == "" {
		http.Error(w, "Session ID required", http.StatusBadRequest)
		return
	}

	// Get session
	session, err := h.sessionRepo.FindBySessionID(sessionID)
	if err != nil {
		h.log.Error().Err(err).Str("session_id", sessionID).Msg("Session not found")
		http.Error(w, "Session not found", http.StatusNotFound)
		return
	}

	// Get IDE state
	ideState, err := h.ideStateRepo.FindBySessionID(sessionID)
	if err != nil && err != gorm.ErrRecordNotFound {
		h.log.Error().Err(err).Msg("Failed to load IDE state")
	}

	// Get terminal history
	terminalHistory, err := h.terminalCmdRepo.GetAll(sessionID)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to load terminal history")
		terminalHistory = []models.TerminalCommand{}
	}

	// Get file tree
	fileTree, err := h.fileTreeRepo.FindBySessionID(sessionID)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to load file tree")
		fileTree = []models.FileTreeNode{}
	}

	// Get chat history
	var chatHistory []models.ChatMessage
	if err := h.db.Where("session_id = ?", sessionID).
		Order("timestamp ASC").
		Find(&chatHistory).Error; err != nil {
		h.log.Error().Err(err).Msg("Failed to load chat history")
		chatHistory = []models.ChatMessage{}
	}

	// Get recent version history (last 50 versions)
	versionHistory, err := h.codeVersionRepo.FindBySessionID(sessionID, 50)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to load version history")
		versionHistory = []models.CodeVersion{}
	}

	response := SessionStateResponse{
		Session:         session,
		IDEState:        ideState,
		TerminalHistory: terminalHistory,
		FileTree:        fileTree,
		ChatHistory:     chatHistory,
		VersionHistory:  versionHistory,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetVersionHistory returns version history for a session
func (h *SessionStateHandler) GetVersionHistory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID := vars["id"]

	if sessionID == "" {
		http.Error(w, "Session ID required", http.StatusBadRequest)
		return
	}

	// Get version history (last 100 versions)
	versions, err := h.codeVersionRepo.FindBySessionID(sessionID, 100)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to load version history")
		http.Error(w, "Failed to load version history", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(versions)
}
