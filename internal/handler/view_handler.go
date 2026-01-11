package handlers

import (
	"fmt"
	"net/http"
	"sync"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog"

	"github.com/conceptcodes/fragment-go/internal/models"
	"github.com/conceptcodes/fragment-go/internal/repository"
	"github.com/conceptcodes/fragment-go/views"
)

type ViewHandler struct {
	log         *zerolog.Logger
	sessionRepo repository.SessionRepository
	upgrader    websocket.Upgrader
	clients     map[*websocket.Conn]string
	mu          sync.Mutex
}

func NewViewHandler(
	log *zerolog.Logger,
	sessionRepo repository.SessionRepository,
) *ViewHandler {
	return &ViewHandler{
		log:         log,
		sessionRepo: sessionRepo,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
		clients: make(map[*websocket.Conn]string),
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
	session := models.Session{
		SessionID: uuid.NewString(),
		IPAddress: r.RemoteAddr,
	}

	if err := h.sessionRepo.Create(&session); err != nil {
		http.Error(w, "Failed to create session", http.StatusInternalServerError)
		return
	}

	url := fmt.Sprintf("/code/%s", session.SessionID)
	h.log.Info().Str("session_id", session.SessionID).Msg("New session created")

	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to upgrade to WebSocket")
		http.Error(w, "Failed to upgrade to WebSocket", http.StatusInternalServerError)
		return
	}

	h.mu.Lock()
	h.clients[conn] = r.RemoteAddr
	h.mu.Unlock()

	h.broadcastConnectedUsers()

	go h.handleWebSocket(conn, session.SessionID)

	w.Header().Set("HX-Redirect", url)
	w.WriteHeader(http.StatusOK)
}

func (h *ViewHandler) handleWebSocket(conn *websocket.Conn, sessionID string) {
	defer func() {
		h.mu.Lock()
		delete(h.clients, conn)
		h.mu.Unlock()
		h.broadcastConnectedUsers()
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

	data := models.IdeData{
		SessionID:  id,
		SourceCode: "console.log('Hello World!')",
		Language:   "typescript",
	}

	views.Code(data).Render(r.Context(), w)
}

func (h *ViewHandler) Get404Handler(w http.ResponseWriter, r *http.Request) {
	views.NotFound().Render(r.Context(), w)
}

func (h *ViewHandler) broadcastConnectedUsers() {
	h.mu.Lock()
	defer h.mu.Unlock()

	connectedUsers := make([]string, 0, len(h.clients))
	for _, id := range h.clients {
		connectedUsers = append(connectedUsers, id)
	}

	message := map[string]any{
		"connected_users": connectedUsers,
		"count":           len(connectedUsers),
	}

	for conn := range h.clients {
		err := conn.WriteJSON(message)
		if err != nil {
			h.log.Error().Err(err).Msg("Error writing WebSocket message")
			conn.Close()
			delete(h.clients, conn)
		}
	}
}
