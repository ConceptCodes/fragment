package handlers

import (
	"net/http"
	"time"

	"github.com/conceptcodes/fragment-go/internal/models"
	"github.com/conceptcodes/fragment-go/internal/repository"
	"github.com/conceptcodes/fragment-go/views/components"
	"github.com/gorilla/mux"
	"github.com/rs/zerolog"
)

type FileHandler struct {
	log          *zerolog.Logger
	fileTreeRepo repository.FileTreeRepository
	sessionRepo  repository.SessionRepository
	// Using a channel or interface for broadcasting would be cleaner,
	// but for now we might need to access the hub or a broadcast function.
	// In this architecture, we will simply rely on the client to refresh or
	// we can return the updated HTML directly.
	// Ideally, we should trigger a WS broadcast here.
}

func NewFileHandler(
	log *zerolog.Logger,
	fileTreeRepo repository.FileTreeRepository,
	sessionRepo repository.SessionRepository,
) *FileHandler {
	return &FileHandler{
		log:          log,
		fileTreeRepo: fileTreeRepo,
		sessionRepo:  sessionRepo,
	}
}

// HandleCreateFile handles POST /session/{id}/files
func (h *FileHandler) HandleCreateFile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID := vars["id"]

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	type_ := r.FormValue("type") // "file" or "folder"
	parentPath := r.FormValue("parent_path")

	// Default to project root if not specified
	if parentPath == "" {
		parentPath = "project"
	}

	// Construct full path
	fullPath := parentPath + "/" + name
	if parentPath == "" || parentPath == "." {
		fullPath = name // Should ideally always utilize a root like "project"
	}

	isFolder := type_ == "folder"

	node := &models.FileTreeNode{
		SessionID:  sessionID,
		Path:       fullPath,
		Name:       name,
		IsFolder:   isFolder,
		ParentPath: parentPath,
		// Empty content for new files
		Content:   "",
		CreatedBy: "user", // TODO: Get from context/session
		UpdatedAt: time.Now(),
	}

	if err := h.fileTreeRepo.Create(node); err != nil {
		h.log.Error().Err(err).Msg("Failed to create file node")
		http.Error(w, "Failed to create item", http.StatusInternalServerError)
		return
	}

	// Return the updated file tree
	// We need to fetch the language and file tree for the view
	session, err := h.sessionRepo.FindBySessionID(sessionID)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to fetch session")
		http.Error(w, "Session not found", http.StatusNotFound)
		return
	}

	// Fetch the updated file tree
	fileTree, err := h.fileTreeRepo.FindBySessionID(sessionID)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to fetch file tree")
		http.Error(w, "Failed to fetch file tree", http.StatusInternalServerError)
		return
	}

	components.FileExplorer(session.Language, sessionID, fileTree).Render(r.Context(), w)
}

// HandleDeleteFile handles DELETE /session/{id}/files
func (h *FileHandler) HandleDeleteFile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID := vars["id"]

	// We expect path in the query string or body since it's a DELETE
	path := r.URL.Query().Get("path")
	if path == "" {
		http.Error(w, "Path required", http.StatusBadRequest)
		return
	}

	if err := h.fileTreeRepo.Delete(sessionID, path); err != nil {
		h.log.Error().Err(err).Msg("Failed to delete file node")
		http.Error(w, "Failed to delete item", http.StatusInternalServerError)
		return
	}

	session, err := h.sessionRepo.FindBySessionID(sessionID)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to fetch session")
		http.Error(w, "Session not found", http.StatusNotFound)
		return
	}

	// Fetch the updated file tree
	fileTree, err := h.fileTreeRepo.FindBySessionID(sessionID)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to fetch file tree")
		http.Error(w, "Failed to fetch file tree", http.StatusInternalServerError)
		return
	}

	components.FileExplorer(session.Language, sessionID, fileTree).Render(r.Context(), w)
}

// HandleGetFileTree handles GET /session/{id}/files/tree
// Used for refreshing the tree via HTMX (e.g. triggered by WS event)
func (h *FileHandler) HandleGetFileTree(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID := vars["id"]

	session, err := h.sessionRepo.FindBySessionID(sessionID)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to fetch session")
		http.Error(w, "Session not found", http.StatusNotFound)
		return
	}

	fileTree, err := h.fileTreeRepo.FindBySessionID(sessionID)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to fetch file tree")
		http.Error(w, "Failed to fetch file tree", http.StatusInternalServerError)
		return
	}

	components.FileExplorer(session.Language, sessionID, fileTree).Render(r.Context(), w)
}
