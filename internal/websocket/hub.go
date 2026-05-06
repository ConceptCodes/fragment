package websocket

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	goredis "github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"gorm.io/gorm"

	"github.com/conceptcodes/fragment-go/internal/models"
	"github.com/conceptcodes/fragment-go/internal/repository"
)

const (
	redisChannelPrefix      = "ws:room:"
	redisReconnectBaseDelay = 1 * time.Second
	redisReconnectMaxDelay  = 30 * time.Second
	redisPublishTimeout     = 5 * time.Second
)

type RedisPubSubClient interface {
	Publish(channel string, message []byte) error
	Subscribe(channels ...string) *goredis.PubSub
	Context() context.Context
}

type Hub struct {
	sessions   map[string]*SessionRoom
	register   chan *Client
	unregister chan *Client
	broadcast  chan Message
	mu         sync.RWMutex
	log        *zerolog.Logger
	db         *gorm.DB

	redisClient RedisPubSubClient
	instanceID  string
	subs        map[string]*goredis.PubSub
	subsMu      sync.RWMutex
	ctx         context.Context
	cancel      context.CancelFunc

	sessionRepo     repository.SessionRepository
	codeVersionRepo repository.CodeVersionRepository
	terminalCmdRepo repository.TerminalCommandRepository
	fileTreeRepo    repository.FileTreeRepository
	ideStateRepo    repository.IDEStateRepository
}

type SessionRoom struct {
	ID        string
	Clients   map[*Client]bool
	Code      string
	Language  string
	UserCount int
	mu        sync.RWMutex
}

type Client struct {
	ID        string
	SessionID string
	Username  string
	Hub       *Hub
	Conn      *websocket.Conn
	Send      chan []byte
}

type Message struct {
	Type      string      `json:"type"`
	SessionID string      `json:"session_id"`
	Username  string      `json:"username,omitempty"`
	Data      interface{} `json:"data,omitempty"`
	Language  string      `json:"language,omitempty"`
	Timestamp int64       `json:"timestamp,omitempty"`
}

type redisEnvelope struct {
	InstanceID string  `json:"instance_id"`
	Message    Message `json:"message"`
}

func NewHub(log *zerolog.Logger, db *gorm.DB) *Hub {
	ctx, cancel := context.WithCancel(context.Background())
	return &Hub{
		sessions:        make(map[string]*SessionRoom),
		register:        make(chan *Client),
		unregister:      make(chan *Client),
		broadcast:       make(chan Message),
		log:             log,
		db:              db,
		instanceID:      uuid.New().String(),
		subs:            make(map[string]*goredis.PubSub),
		ctx:             ctx,
		cancel:          cancel,
		sessionRepo:     repository.NewSessionRepository(db),
		codeVersionRepo: repository.NewCodeVersionRepository(db),
		terminalCmdRepo: repository.NewTerminalCommandRepository(db),
		fileTreeRepo:    repository.NewFileTreeRepository(db),
		ideStateRepo:    repository.NewIDEStateRepository(db),
	}
}

func (h *Hub) SetRedisClient(rc RedisPubSubClient) {
	h.redisClient = rc
	h.log.Info().Str("instance_id", h.instanceID).Msg("Redis pub/sub enabled for hub")
}

func (h *Hub) redisEnabled() bool {
	return h.redisClient != nil
}

func channelName(sessionID string) string {
	return redisChannelPrefix + sessionID
}

func (h *Hub) Run() {
	for {
		select {
		case <-h.ctx.Done():
			h.shutdown()
			return

		case client := <-h.register:
			h.mu.Lock()
			if room, exists := h.sessions[client.SessionID]; exists {
				room.mu.Lock()
				room.Clients[client] = true
				room.UserCount = len(room.Clients)
				room.mu.Unlock()

				if h.db != nil {
					initMsg := Message{
						Type:      "init",
						SessionID: client.SessionID,
						Data: map[string]interface{}{
							"code":     room.Code,
							"language": room.Language,
						},
						Language: room.Language,
					}

					client.Send <- initMsg.toJSON()
				}

				go h.publishMessage(Message{
					Type:      "user_count",
					SessionID: client.SessionID,
					Data:      room.UserCount,
				})
			} else {
				code := ""
				language := ""
				if h.db != nil {
					if session, err := h.sessionRepo.FindBySessionID(client.SessionID); err == nil && session != nil {
						code = session.Code
						language = session.Language
					} else if err != nil {
						h.log.Warn().Err(err).Str("session_id", client.SessionID).Msg("Failed to load session state for websocket room")
					}
				}

				h.sessions[client.SessionID] = &SessionRoom{
					ID:        client.SessionID,
					Clients:   map[*Client]bool{client: true},
					Code:      code,
					Language:  language,
					UserCount: 1,
				}
				if h.db != nil {
					initMsg := Message{
						Type:      "init",
						SessionID: client.SessionID,
						Data: map[string]interface{}{
							"code":     code,
							"language": language,
						},
						Language: language,
					}
					client.Send <- initMsg.toJSON()
				}

				if h.redisEnabled() {
					go h.subscribeToRoom(client.SessionID)
				}
				if h.db != nil {
					go h.publishMessage(Message{
						Type:      "user_count",
						SessionID: client.SessionID,
						Data:      1,
					})
				}
			}
			h.mu.Unlock()

		case client := <-h.unregister:
			h.mu.Lock()
			if room, exists := h.sessions[client.SessionID]; exists {
				room.mu.Lock()
				delete(room.Clients, client)
				room.UserCount = len(room.Clients)
				room.mu.Unlock()

				go h.publishMessage(Message{
					Type:      "user_count",
					SessionID: client.SessionID,
					Data:      room.UserCount,
				})

				go h.publishMessage(Message{
					Type:      "leave",
					SessionID: client.SessionID,
					Username:  client.Username,
				})

				if room.UserCount == 0 {
					h.unsubscribeFromRoom(client.SessionID)
					delete(h.sessions, client.SessionID)
				}
			}
			h.mu.Unlock()

		case message := <-h.broadcast:
			h.publishMessage(message)
		}
	}
}

func (h *Hub) Stop() {
	h.cancel()
}

func (h *Hub) shutdown() {
	h.mu.Lock()
	defer h.mu.Unlock()

	for _, room := range h.sessions {
		for client := range room.Clients {
			close(client.Send)
		}
	}

	h.subsMu.Lock()
	for sessionID, sub := range h.subs {
		_ = sub.Close()
		delete(h.subs, sessionID)
	}
	h.subsMu.Unlock()
	h.log.Info().Str("instance_id", h.instanceID).Msg("Hub shut down, all subscriptions closed")
}

func (h *Hub) GetActiveConnectionCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	total := 0
	for _, room := range h.sessions {
		total += len(room.Clients)
	}
	return total
}

func (h *Hub) Shutdown() {
	h.cancel()
}

func (h *Hub) WaitForConnectionsDrained(timeout time.Duration) bool {
	timeoutChan := time.After(timeout)
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-timeoutChan:
			return false
		case <-ticker.C:
			if h.GetActiveConnectionCount() == 0 {
				return true
			}
		}
	}
}

func (h *Hub) publishMessage(message Message) {
	if !h.redisEnabled() {
		h.deliverLocally(message)
		return
	}

	envelope := redisEnvelope{
		InstanceID: h.instanceID,
		Message:    message,
	}

	data, err := json.Marshal(envelope)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to marshal message for Redis publish")
		h.deliverLocally(message)
		return
	}

	if err := h.redisClient.Publish(channelName(message.SessionID), data); err != nil {
		h.log.Error().Err(err).Str("session_id", message.SessionID).Msg("Redis publish failed, falling back to local delivery")
		h.deliverLocally(message)
	}
}

func (h *Hub) subscribeToRoom(sessionID string) {
	h.subsMu.Lock()
	if _, exists := h.subs[sessionID]; exists {
		h.subsMu.Unlock()
		return
	}

	channel := channelName(sessionID)
	sub := h.redisClient.Subscribe(channel)
	h.subs[sessionID] = sub
	h.subsMu.Unlock()

	h.log.Info().Str("channel", channel).Str("instance_id", h.instanceID).Msg("Subscribed to Redis channel")

	h.listenSubscription(sessionID, sub)
}

func (h *Hub) listenSubscription(sessionID string, sub *goredis.PubSub) {
	defer func() {
		_ = sub.Close()
		h.subsMu.Lock()
		delete(h.subs, sessionID)
		h.subsMu.Unlock()
	}()

	ch := sub.Channel()
	delay := redisReconnectBaseDelay

	for {
		select {
		case <-h.ctx.Done():
			return
		case msg, ok := <-ch:
			if !ok {
				h.log.Warn().Str("session_id", sessionID).Msg("Redis subscription channel closed, attempting reconnect")
				if !h.reconnectSubscription(sessionID, &delay) {
					return
				}

				h.subsMu.RLock()
				newSub, exists := h.subs[sessionID]
				h.subsMu.RUnlock()
				if !exists {
					return
				}
				ch = newSub.Channel()
				continue
			}

			delay = redisReconnectBaseDelay

			var envelope redisEnvelope
			if err := json.Unmarshal([]byte(msg.Payload), &envelope); err != nil {
				h.log.Error().Err(err).Msg("Failed to unmarshal Redis message")
				continue
			}

			if envelope.InstanceID == h.instanceID {
				h.deliverLocally(envelope.Message)
				continue
			}

			h.deliverLocally(envelope.Message)
		}
	}
}

func (h *Hub) reconnectSubscription(sessionID string, delay *time.Duration) bool {
	for attempt := 1; ; attempt++ {
		select {
		case <-h.ctx.Done():
			return false
		case <-time.After(*delay):
		}

		h.mu.RLock()
		_, roomExists := h.sessions[sessionID]
		h.mu.RUnlock()
		if !roomExists {
			return false
		}

		channel := channelName(sessionID)
		newSub := h.redisClient.Subscribe(channel)

		ctx, cancel := context.WithTimeout(h.ctx, 5*time.Second)
		_, err := newSub.Receive(ctx)
		cancel()

		if err != nil {
			h.log.Warn().Err(err).Int("attempt", attempt).Str("session_id", sessionID).Msg("Redis reconnect failed, retrying")
			*delay *= 2
			if *delay > redisReconnectMaxDelay {
				*delay = redisReconnectMaxDelay
			}
			_ = newSub.Close()
			continue
		}

		h.subsMu.Lock()
		h.subs[sessionID] = newSub
		h.subsMu.Unlock()

		h.log.Info().Str("session_id", sessionID).Int("attempt", attempt).Msg("Redis subscription reconnected")
		*delay = redisReconnectBaseDelay
		return true
	}
}

func (m Message) toJSON() []byte {
	data, _ := json.Marshal(m)
	return data
}

func (h *Hub) HandleMessage(message Message) {
	h.publishMessage(message)
}

func (h *Hub) deliverLocally(message Message) {
	switch message.Type {
	case "init", "code", "chat", "execution", "user_count", "join", "leave", "file_tree", "ide_state", "terminal":
		h.mu.RLock()
		if room, exists := h.sessions[message.SessionID]; exists {
			room.mu.Lock()
			for client := range room.Clients {
				select {
				case client.Send <- message.toJSON():
				default:
					close(client.Send)
					delete(room.Clients, client)
				}
			}
			room.UserCount = len(room.Clients)
			room.mu.Unlock()
		}
		h.mu.RUnlock()
	default:
		h.log.Warn().Str("type", message.Type).Msg("Unknown message type")
	}
}

func (h *Hub) unsubscribeFromRoom(sessionID string) {
	if !h.redisEnabled() {
		return
	}

	h.subsMu.Lock()
	sub, exists := h.subs[sessionID]
	if exists {
		_ = sub.Close()
		delete(h.subs, sessionID)
	}
	h.subsMu.Unlock()

	if exists {
		h.log.Info().Str("channel", channelName(sessionID)).Msg("Unsubscribed from Redis channel")
	}
}

func (h *Hub) GetInstanceID() string {
	return h.instanceID
}

func (h *Hub) HandleClientMessage(client *Client, messageType string, data map[string]interface{}) {
	// Use username from message data if provided, otherwise use client.Username
	username := client.Username
	if msgUsername, ok := data["username"].(string); ok && msgUsername != "" {
		username = msgUsername
	}

	// Extract message data for broadcast payloads clients consume directly.
	var messageData interface{}
	switch messageType {
	case "chat", "code", "file_tree":
		messageData = data["data"]
	default:
		messageData = data
	}

	message := Message{
		Type:      messageType,
		SessionID: client.SessionID,
		Username:  username,
		Data:      messageData,
		Timestamp: time.Now().Unix(),
	}

	// Persist to database based on message type
	go h.persistMessage(client, messageType, data)

	// Broadcast to all clients
	h.broadcast <- message
}

// persistMessage saves messages to the database
func (h *Hub) persistMessage(client *Client, messageType string, data map[string]interface{}) {
	switch messageType {
	case "code":
		h.persistCodeChange(client, data)
	case "chat":
		h.persistChatMessage(client, data)
	case "execution":
		h.persistExecution(client, data)
	case "terminal":
		h.persistTerminalCommand(client, data)
	case "file_tree":
		h.persistFileTree(client, data)
	case "ide_state":
		h.persistIDEState(client, data)
	}
}

func (h *Hub) persistCodeChange(client *Client, data map[string]interface{}) {
	code, ok := data["data"].(string)
	if !ok {
		code, ok = data["code"].(string)
	}
	if !ok {
		h.log.Warn().Msg("Invalid code data")
		return
	}

	// Update session code
	session, err := h.sessionRepo.FindBySessionID(client.SessionID)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to find session for code update")
		return
	}

	session.Code = code
	if err := h.db.Save(session).Error; err != nil {
		h.log.Error().Err(err).Msg("Failed to update session code")
		return
	}

	// Create version history entry
	version := &models.CodeVersion{
		SessionID:  client.SessionID,
		Code:       code,
		Language:   session.Language,
		Username:   client.Username,
		ChangeType: "edit",
		Timestamp:  time.Now(),
	}

	if err := h.codeVersionRepo.Create(version); err != nil {
		h.log.Error().Err(err).Msg("Failed to create code version")
	}

	// Update in-memory room state
	h.mu.RLock()
	if room, exists := h.sessions[client.SessionID]; exists {
		room.mu.Lock()
		room.Code = code
		room.mu.Unlock()
	}
	h.mu.RUnlock()
}

func (h *Hub) persistChatMessage(client *Client, data map[string]interface{}) {
	// Support both "message" (from frontend) and "data" (direct message) fields
	var message string

	if msg, exists := data["message"].(string); exists {
		message = msg
	} else if msg, exists := data["data"].(string); exists {
		message = msg
	} else {
		h.log.Warn().Msg("Invalid chat message data")
		return
	}

	// Use username from message data if provided, otherwise use client.Username
	username := client.Username
	if msgUsername, exists := data["username"].(string); exists && msgUsername != "" {
		username = msgUsername
	}

	chatMsg := &models.ChatMessage{
		SessionID: client.SessionID,
		Username:  username,
		Message:   message,
		Timestamp: time.Now(),
	}

	if err := h.db.Create(chatMsg).Error; err != nil {
		h.log.Error().Err(err).Msg("Failed to save chat message")
	}
}

func (h *Hub) persistExecution(client *Client, data map[string]interface{}) {
	code, _ := data["code"].(string)
	output, _ := data["output"].(string)
	errorMsg, _ := data["error"].(string)
	language, _ := data["language"].(string)

	execLog := &models.ExecutionLog{
		SessionID: client.SessionID,
		Code:      code,
		Output:    output,
		Error:     errorMsg,
		Language:  language,
		Timestamp: time.Now(),
	}

	if err := h.db.Create(execLog).Error; err != nil {
		h.log.Error().Err(err).Msg("Failed to save execution log")
	}
}

func (h *Hub) persistTerminalCommand(client *Client, data map[string]interface{}) {
	command, ok := data["command"].(string)
	if !ok {
		h.log.Warn().Msg("Invalid terminal command data")
		return
	}

	output, _ := data["output"].(string)
	exitCode, _ := data["exit_code"].(float64)

	termCmd := &models.TerminalCommand{
		SessionID: client.SessionID,
		Command:   command,
		Output:    output,
		ExitCode:  int(exitCode),
		Username:  client.Username,
		Timestamp: time.Now(),
	}

	if err := h.terminalCmdRepo.Create(termCmd); err != nil {
		h.log.Error().Err(err).Msg("Failed to save terminal command")
	}
}

func (h *Hub) persistFileTree(client *Client, data map[string]interface{}) {
	if nested, ok := data["data"].(map[string]interface{}); ok {
		data = nested
	}

	action, _ := data["action"].(string)
	path, _ := data["path"].(string)
	if action == "" || path == "" {
		h.log.Warn().Str("action", action).Str("path", path).Msg("Invalid file tree message")
		return
	}

	switch action {
	case "create":
		name, _ := data["name"].(string)
		if name == "" {
			name = path
			if idx := strings.LastIndex(path, "/"); idx >= 0 && idx+1 < len(path) {
				name = path[idx+1:]
			}
		}
		parentPath, _ := data["parent_path"].(string)
		isFolder, _ := data["is_folder"].(bool)
		if isDirectory, ok := data["is_directory"].(bool); ok {
			isFolder = isDirectory
		}
		content, _ := data["content"].(string)

		node := &models.FileTreeNode{
			SessionID:  client.SessionID,
			Path:       path,
			Name:       name,
			IsFolder:   isFolder,
			ParentPath: parentPath,
			Content:    content,
			CreatedBy:  client.Username,
			UpdatedAt:  time.Now(),
		}
		if err := h.fileTreeRepo.Create(node); err != nil {
			h.log.Error().Err(err).Msg("Failed to create file tree node")
		}

	case "update":
		node, err := h.fileTreeRepo.FindByPath(client.SessionID, path)
		if err != nil {
			h.log.Error().Err(err).Msg("Failed to find file tree node")
			return
		}
		if content, ok := data["content"].(string); ok {
			node.Content = content
		}
		if isExpanded, ok := data["is_expanded"].(bool); ok {
			node.IsExpanded = isExpanded
		}
		node.UpdatedAt = time.Now()
		if err := h.fileTreeRepo.Update(node); err != nil {
			h.log.Error().Err(err).Msg("Failed to update file tree node")
		}

	case "delete":
		if err := h.fileTreeRepo.Delete(client.SessionID, path); err != nil {
			h.log.Error().Err(err).Msg("Failed to delete file tree node")
		}
	}
}

func (h *Hub) persistIDEState(client *Client, data map[string]interface{}) {
	state := &models.IDEState{
		SessionID: client.SessionID,
	}

	// Map data to state fields
	if val, ok := data["terminal_height"].(float64); ok {
		state.TerminalHeight = int(val)
	}
	if val, ok := data["sidebar_width"].(float64); ok {
		state.SidebarWidth = int(val)
	}
	if val, ok := data["is_sidebar_collapsed"].(bool); ok {
		state.IsSidebarCollapsed = val
	}
	if val, ok := data["is_terminal_collapsed"].(bool); ok {
		state.IsTerminalCollapsed = val
	}
	if val, ok := data["is_chat_collapsed"].(bool); ok {
		state.IsChatCollapsed = val
	}
	if val, ok := data["cursor_line"].(float64); ok {
		state.CursorLine = int(val)
	}
	if val, ok := data["cursor_column"].(float64); ok {
		state.CursorColumn = int(val)
	}
	if val, ok := data["scroll_top"].(float64); ok {
		state.ScrollTop = int(val)
	}
	if val, ok := data["active_file_path"].(string); ok {
		state.ActiveFilePath = val
	}
	if val, ok := data["terminal_scroll_top"].(float64); ok {
		state.TerminalScrollTop = int(val)
	}

	if err := h.ideStateRepo.Upsert(state); err != nil {
		h.log.Error().Err(err).Msg("Failed to save IDE state")
	}
}
