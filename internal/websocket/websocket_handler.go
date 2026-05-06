package websocket

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog"
	"gorm.io/gorm"

	"github.com/conceptcodes/fragment-go/internal/repository"
)

type WebSocketHandler struct {
	log         *zerolog.Logger
	hub         *Hub
	db          *gorm.DB
	sessionRepo repository.SessionRepository
	validator   *SchemaValidator
}

func NewWebSocketHandler(
	log *zerolog.Logger,
	hub *Hub,
	db *gorm.DB,
	sessionRepo repository.SessionRepository,
) *WebSocketHandler {
	return &WebSocketHandler{
		log:         log,
		hub:         hub,
		db:          db,
		sessionRepo: sessionRepo,
		validator:   NewSchemaValidator(),
	}
}

func (h *WebSocketHandler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID := vars["id"]
	if sessionID == "" {
		sessionID = r.URL.Query().Get("session_id")
	}

	if sessionID == "" {
		h.log.Error().Msg("Session ID required")
		http.Error(w, "Session ID required", http.StatusBadRequest)
		return
	}

	session, err := h.sessionRepo.FindBySessionID(sessionID)
	if err != nil {
		h.log.Error().Err(err).Str("session_id", sessionID).Msg("Session not found")
		http.Error(w, "Session not found", http.StatusUnauthorized)
		return
	}

	if !session.IsActive || time.Now().After(session.ExpiresAt) {
		h.log.Warn().Str("session_id", sessionID).Msg("Session expired or inactive")
		http.Error(w, "Session expired or inactive", http.StatusUnauthorized)
		return
	}

	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin:     h.checkOrigin,
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to upgrade to WebSocket")
		http.Error(w, "Failed to upgrade to WebSocket", http.StatusInternalServerError)
		return
	}

	username := r.URL.Query().Get("username")
	if username == "" {
		username = "Anonymous"
	}

	client := &Client{
		ID:        generateClientID(),
		SessionID: sessionID,
		Username:  username,
		Hub:       h.hub,
		Conn:      conn,
		Send:      make(chan []byte, 256),
	}

	h.hub.register <- client

	go h.writeClient(client)
	go h.readClient(client)
}

func (h *WebSocketHandler) checkOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}

	originURL, err := url.Parse(origin)
	if err != nil {
		h.log.Warn().Str("origin", origin).Msg("Failed to parse origin URL")
		return false
	}

	originHost := strings.ToLower(originURL.Hostname())
	requestHost := normalizeHost(r.Host)
	if originHost != "" && requestHost != "" && originHost == requestHost {
		return true
	}

	allowedOrigins := getAllowedOrigins()
	for _, allowed := range allowedOrigins {
		if allowed == "*" {
			return true
		}
		allowedHost := normalizeHost(allowed)
		if allowedHost == "" {
			continue
		}
		if originHost == allowedHost || strings.HasSuffix(originHost, "."+allowedHost) {
			return true
		}
	}

	h.log.Warn().Str("origin", origin).Strs("allowed", allowedOrigins).Msg("WebSocket origin rejected")
	return false
}

func getAllowedOrigins() []string {
	var allowed []string

	if origins := os.Getenv("ALLOWED_ORIGINS"); origins != "" {
		for _, origin := range strings.Split(origins, ",") {
			if trimmed := strings.TrimSpace(origin); trimmed != "" {
				allowed = append(allowed, trimmed)
			}
		}
		return allowed
	}

	allowed = []string{
		"localhost",
		"127.0.0.1",
	}

	if domain := os.Getenv("RAILWAY_PUBLIC_DOMAIN"); domain != "" {
		allowed = append(allowed, domain)
	}

	return allowed
}

func normalizeHost(value string) string {
	trimmed := strings.TrimSpace(strings.ToLower(value))
	if trimmed == "" {
		return ""
	}

	if strings.Contains(trimmed, "://") {
		if parsed, err := url.Parse(trimmed); err == nil {
			return strings.ToLower(parsed.Hostname())
		}
	}

	if host, _, err := net.SplitHostPort(trimmed); err == nil {
		return strings.ToLower(host)
	}

	if strings.Contains(trimmed, ":") {
		parts := strings.Split(trimmed, ":")
		if len(parts) > 0 {
			return strings.ToLower(parts[0])
		}
	}

	return strings.ToLower(trimmed)
}

func (h *WebSocketHandler) writeClient(client *Client) {
	defer func() {
		client.Conn.Close()
		h.hub.unregister <- client
	}()

	for message := range client.Send {
		if err := client.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
			h.log.Error().Err(err).Msg("Error writing WebSocket message")
			return
		}
	}
}

func (h *WebSocketHandler) readClient(client *Client) {
	defer func() {
		client.Conn.Close()
		h.hub.unregister <- client
	}()

	for {
		_, message, err := client.Conn.ReadMessage()
		if err != nil {
			h.log.Error().Err(err).Msg("Error reading WebSocket message")
			break
		}

		h.log.Info().Str("session_id", client.SessionID).Msgf("Received WebSocket message: %s", string(message))

		var data map[string]interface{}
		if err := json.Unmarshal(message, &data); err != nil {
			h.log.Error().Err(err).Msg("Failed to parse WebSocket message")
			continue
		}

		messageType, ok := data["type"].(string)
		if !ok {
			continue
		}

		h.handleMessage(client, messageType, data, message)
	}
}

func (h *WebSocketHandler) HandleMessage(client *Client, messageType string, data map[string]interface{}) {
	rawData, err := json.Marshal(data)
	if err != nil {
		h.log.Error().Err(err).Str("type", messageType).Msg("Failed to marshal WebSocket message for validation")
		return
	}
	h.handleMessage(client, messageType, data, rawData)
}

func (h *WebSocketHandler) handleMessage(client *Client, messageType string, data map[string]interface{}, rawData []byte) {
	// Validate message against schema
	validationResult := h.validator.ValidateRawMessage(rawData, messageType)
	if !validationResult.Valid {
		h.log.Warn().Str("type", messageType).Interface("errors", validationResult.Errors).Msg("Message validation failed")

		// Send error response to client
		errorResponse := h.validator.CreateErrorResponse(validationResult)
		if errorResponse != nil {
			select {
			case client.Send <- errorResponse:
			default:
				close(client.Send)
				h.hub.mu.Lock()
				if room, exists := h.hub.sessions[client.SessionID]; exists {
					room.mu.Lock()
					delete(room.Clients, client)
					room.UserCount = len(room.Clients)
					room.mu.Unlock()
				}
				h.hub.mu.Unlock()
			}
		}
		return
	}

	switch messageType {
	case "chat":
		h.hub.HandleClientMessage(client, "chat", data)
	case "code":
		h.hub.HandleClientMessage(client, "code", data)
	case "execution":
		h.hub.HandleClientMessage(client, "execution", data)
	case "init":
		h.hub.HandleClientMessage(client, "init", data)
	case "user_count":
		h.hub.HandleClientMessage(client, "user_count", data)
	case "leave":
		h.hub.HandleClientMessage(client, "leave", data)
	case "file_tree":
		h.hub.HandleClientMessage(client, "file_tree", data)
	case "ide_state":
		h.hub.HandleClientMessage(client, "ide_state", data)
	default:
		h.log.Warn().Str("type", messageType).Msg("Unknown message type")
	}
}

func generateClientID() string {
	return "client_" + randomString(16)
}

func randomString(length int) string {
	byteLen := (length + 1) / 2
	b := make([]byte, byteLen)
	if _, err := rand.Read(b); err != nil {
		return "fallback-client-id"
	}
	id := hex.EncodeToString(b)
	if len(id) > length {
		return id[:length]
	}
	return id
}
