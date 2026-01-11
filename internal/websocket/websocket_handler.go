package websocket

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type WebSocketHandler struct {
	log *zerolog.Logger
	hub *Hub
	db  *gorm.DB
}

func NewWebSocketHandler(
	log *zerolog.Logger,
	hub *Hub,
	db *gorm.DB,
) *WebSocketHandler {
	return &WebSocketHandler{
		log: log,
		hub: hub,
		db:  db,
	}
}

func (h *WebSocketHandler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to upgrade to WebSocket")
		http.Error(w, "Failed to upgrade to WebSocket", http.StatusInternalServerError)
		return
	}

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

	go h.readClient(client)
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

		h.HandleMessage(client, messageType, data)
	}
}

func (h *WebSocketHandler) HandleMessage(client *Client, messageType string, data map[string]interface{}) {
	switch messageType {
	case "chat":
		h.hub.HandleClientMessage(client, "chat", data)
	case "code":
		h.hub.HandleClientMessage(client, "code", data)
	case "execution":
		h.hub.HandleClientMessage(client, "execution", data)
	default:
		h.log.Warn().Str("type", messageType).Msg("Unknown message type")
	}
}

func generateClientID() string {
	return "client_" + randomString(16)
}

func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[i%len(charset)]
	}
	return string(b)
}
