package handlers

import (
	"fmt"
	"net/http"
	"sync"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog"
	"gorm.io/gorm"

	"github.com/conceptcodes/fragment-go/config"
	"github.com/conceptcodes/fragment-go/internal/models"
	"github.com/conceptcodes/fragment-go/internal/repository"
	"github.com/conceptcodes/fragment-go/views"
)

// ClientInfo holds information about a connected client
type ClientInfo struct {
	RemoteAddr string
	SessionID  string
}

type ViewHandler struct {
	log             *zerolog.Logger
	cfg             *config.Config
	sessionRepo     repository.SessionRepository
	chatRepo        repository.ChatRepository
	codeVersionRepo repository.CodeVersionRepository
	terminalCmdRepo repository.TerminalCommandRepository
	fileTreeRepo    repository.FileTreeRepository
	ideStateRepo    repository.IDEStateRepository
	upgrader        websocket.Upgrader
	// Map of WebSocket connection to client info
	clients map[*websocket.Conn]*ClientInfo
	mu      sync.RWMutex
}

func NewViewHandler(
	log *zerolog.Logger,
	cfg *config.Config,
	sessionRepo repository.SessionRepository,
	chatRepo repository.ChatRepository,
	codeVersionRepo repository.CodeVersionRepository,
	terminalCmdRepo repository.TerminalCommandRepository,
	fileTreeRepo repository.FileTreeRepository,
	ideStateRepo repository.IDEStateRepository,
) *ViewHandler {
	return &ViewHandler{
		log:             log,
		cfg:             cfg,
		sessionRepo:     sessionRepo,
		chatRepo:        chatRepo,
		codeVersionRepo: codeVersionRepo,
		terminalCmdRepo: terminalCmdRepo,
		fileTreeRepo:    fileTreeRepo,
		ideStateRepo:    ideStateRepo,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
		clients: make(map[*websocket.Conn]*ClientInfo),
	}
}

func (h *ViewHandler) GetHomeHandler(w http.ResponseWriter, r *http.Request) {
	totalDevelopers := int64(0)
	totalDevelopers, err := h.sessionRepo.CountByIpAddress()
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to count sessions")
	}

	data := models.HomeData{
		TotalDevelopers: totalDevelopers,
		TotalSessions:   0,
	}

	views.Index(data).Render(r.Context(), w)
}

func (h *ViewHandler) NewSessionHandler(w http.ResponseWriter, r *http.Request) {
	// Parse form data for language
	if err := r.ParseForm(); err != nil {
		h.log.Error().Err(err).Msg("Failed to parse form")
	}

	language := r.FormValue("language")
	if language == "" {
		language = "typescript" // default
	}

	session := models.Session{
		SessionID: uuid.NewString(),
		IPAddress: r.RemoteAddr,
		Language:  language,
	}

	if err := h.sessionRepo.Create(&session); err != nil {
		http.Error(w, "Failed to create session", http.StatusInternalServerError)
		return
	}

	url := fmt.Sprintf("/code/%s", session.SessionID)
	h.log.Info().Str("session_id", session.SessionID).Str("language", language).Msg("New session created")

	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", url)
		w.WriteHeader(http.StatusOK)
	} else {
		http.Redirect(w, r, url, http.StatusSeeOther)
	}
}

// getSessionUserCount returns the number of users connected to a specific session
func (h *ViewHandler) getSessionUserCount(sessionID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	count := 0
	for _, info := range h.clients {
		if info.SessionID == sessionID {
			count++
		}
	}
	return count
}

// getSessionClients returns all clients connected to a specific session
func (h *ViewHandler) getSessionClients(sessionID string) []*websocket.Conn {
	h.mu.RLock()
	defer h.mu.RUnlock()

	var clients []*websocket.Conn
	for conn, info := range h.clients {
		if info.SessionID == sessionID {
			clients = append(clients, conn)
		}
	}
	return clients
}

func (h *ViewHandler) WSHandler(w http.ResponseWriter, r *http.Request) {
	sessionID := r.URL.Query().Get("session_id")
	if sessionID == "" {
		http.Error(w, "Session ID required", http.StatusBadRequest)
		return
	}

	// Check capacity before allowing connection
	currentCount := h.getSessionUserCount(sessionID)
	if h.cfg.Capacity > 0 && currentCount >= h.cfg.Capacity {
		h.log.Warn().
			Str("session_id", sessionID).
			Int("current", currentCount).
			Int("capacity", h.cfg.Capacity).
			Msg("Session at capacity, rejecting connection")
		http.Error(w, "Session is at capacity", http.StatusServiceUnavailable)
		return
	}

	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to upgrade to WebSocket")
		return
	}

	h.mu.Lock()
	h.clients[conn] = &ClientInfo{
		RemoteAddr: r.RemoteAddr,
		SessionID:  sessionID,
	}
	h.mu.Unlock()

	h.broadcastConnectedUsers(sessionID)

	go h.handleWebSocket(conn, sessionID)
}

func (h *ViewHandler) handleWebSocket(conn *websocket.Conn, sessionID string) {
	defer func() {
		h.mu.Lock()
		delete(h.clients, conn)
		h.mu.Unlock()
		h.broadcastConnectedUsers(sessionID)
		conn.Close()
	}()

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			h.log.Error().Err(err).Msg("Error reading WebSocket message")
			break
		}

		h.log.Info().Str("session_id", sessionID).Msgf("Received WebSocket message: %s", message)

		err = conn.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			h.log.Error().Err(err).Msg("Error writing WebSocket message")
			break
		}
	}
}

func (h *ViewHandler) GetIdeHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	if id == "" {
		views.NotFound().Render(r.Context(), w)
		return
	}

	// Get session from database
	session, err := h.sessionRepo.FindBySessionID(id)
	if err != nil {
		h.log.Error().Err(err).Str("session_id", id).Msg("Session not found")
		views.NotFound().Render(r.Context(), w)
		return
	}

	// Get default code based on language
	defaultCode := getDefaultCode(session.Language)
	if session.Code != "" {
		defaultCode = session.Code
	}

	// Get terminal history
	terminalHistory, err := h.terminalCmdRepo.GetAll(id)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to load terminal history")
	}

	// Get file tree
	fileTree, err := h.fileTreeRepo.FindBySessionID(id)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to load file tree")
	}

	// Get chat history
	chatHistory, err := h.chatRepo.GetHistory(id)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to load chat history")
	}

	// Get version history
	versionHistory, err := h.codeVersionRepo.FindBySessionID(id, 50)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to load version history")
	}

	// Get IDE state
	ideState, err := h.ideStateRepo.FindBySessionID(id)
	if err != nil && err != gorm.ErrRecordNotFound {
		h.log.Error().Err(err).Msg("Failed to load IDE state")
	}

	data := models.IdeData{
		SessionID:       id,
		SourceCode:      defaultCode,
		Language:        session.Language,
		Capacity:        h.cfg.Capacity,
		ConnectedUsers:  h.getSessionUserCount(id),
		TerminalHistory: terminalHistory,
		FileTree:        fileTree,
		ChatHistory:     chatHistory,
		VersionHistory:  versionHistory,
		IDEState:        ideState,
	}

	views.Code(data).Render(r.Context(), w)
}

func (h *ViewHandler) Get404Handler(w http.ResponseWriter, r *http.Request) {
	views.NotFound().Render(r.Context(), w)
}

// broadcastConnectedUsers sends the current connected users to all clients in a session
func (h *ViewHandler) broadcastConnectedUsers(sessionID string) {
	h.mu.RLock()

	connectedUsers := make([]string, 0)
	var sessionClients []*websocket.Conn

	for conn, info := range h.clients {
		if info.SessionID == sessionID {
			connectedUsers = append(connectedUsers, info.RemoteAddr)
			sessionClients = append(sessionClients, conn)
		}
	}
	h.mu.RUnlock()

	message := map[string]any{
		"type":            "users_update",
		"connected_users": connectedUsers,
		"count":           len(connectedUsers),
		"capacity":        h.cfg.Capacity,
	}

	for _, conn := range sessionClients {
		err := conn.WriteJSON(message)
		if err != nil {
			h.log.Error().Err(err).Msg("Error writing WebSocket message")
			h.mu.Lock()
			conn.Close()
			delete(h.clients, conn)
			h.mu.Unlock()
		}
	}
}

// getDefaultCode returns starter code for the given language
func getDefaultCode(language string) string {
	switch language {
	case "go":
		return `package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}
`
	case "python":
		return `def main():
    print("Hello, World!")

if __name__ == "__main__":
    main()
`
	case "javascript":
		return `console.log("Hello, World!");
`
	case "typescript":
		return `const greeting: string = "Hello, World!";
console.log(greeting);
`
	default:
		return `// Start coding here...
`
	}
}
