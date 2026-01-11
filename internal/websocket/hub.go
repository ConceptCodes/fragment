package websocket

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog"
	"gorm.io/gorm"

	"github.com/conceptcodes/fragment-go/internal/models"
	"github.com/conceptcodes/fragment-go/internal/repository"
)

type Hub struct {
	sessions   map[string]*SessionRoom
	register   chan *Client
	unregister chan *Client
	broadcast  chan Message
	mu         sync.RWMutex
	log        *zerolog.Logger
	db         *gorm.DB

	// Repositories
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

func NewHub(log *zerolog.Logger, db *gorm.DB) *Hub {
	return &Hub{
		sessions:        make(map[string]*SessionRoom),
		register:        make(chan *Client),
		unregister:      make(chan *Client),
		broadcast:       make(chan Message),
		log:             log,
		db:              db,
		sessionRepo:     repository.NewSessionRepository(db),
		codeVersionRepo: repository.NewCodeVersionRepository(db),
		terminalCmdRepo: repository.NewTerminalCommandRepository(db),
		fileTreeRepo:    repository.NewFileTreeRepository(db),
		ideStateRepo:    repository.NewIDEStateRepository(db),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			if room, exists := h.sessions[client.SessionID]; exists {
				room.mu.Lock()
				room.Clients[client] = true
				room.UserCount = len(room.Clients)
				room.mu.Unlock()

				initMsg := Message{
					Type:      "init",
					SessionID: client.SessionID,
					Data:      room.Code,
					Language:  room.Language,
				}

				client.Send <- initMsg.toJSON()

				h.broadcast <- Message{
					Type:      "user_count",
					SessionID: client.SessionID,
					Data:      room.UserCount,
				}
			} else {
				h.sessions[client.SessionID] = &SessionRoom{
					ID:        client.SessionID,
					Clients:   map[*Client]bool{client: true},
					UserCount: 1,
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

				h.broadcast <- Message{
					Type:      "user_count",
					SessionID: client.SessionID,
					Data:      room.UserCount,
				}

				h.broadcast <- Message{
					Type:      "user_count",
					SessionID: client.SessionID,
					Data:      room.UserCount,
				}

				h.broadcast <- Message{
					Type:      "leave",
					SessionID: client.SessionID,
					Username:  client.Username,
				}

				if room.UserCount == 0 {
					delete(h.sessions, client.SessionID)
				}
			}
			h.mu.Unlock()

		case message := <-h.broadcast:
			h.HandleMessage(message)
		}
	}
}

func (m Message) toJSON() []byte {
	data, _ := json.Marshal(m)
	return data
}

func (h *Hub) HandleMessage(message Message) {
	switch message.Type {
	case "init", "code", "chat", "execution", "user_count", "leave":
		h.mu.RLock()
		if room, exists := h.sessions[message.SessionID]; exists {
			room.mu.RLock()
			for client := range room.Clients {
				select {
				case client.Send <- message.toJSON():
				default:
					close(client.Send)
					delete(room.Clients, client)
				}
			}
			room.mu.RUnlock()
		}
		h.mu.RUnlock()
	default:
		h.log.Warn().Str("type", message.Type).Msg("Unknown message type")
	}
}

func (h *Hub) HandleClientMessage(client *Client, messageType string, data map[string]interface{}) {
	message := Message{
		Type:      messageType,
		SessionID: client.SessionID,
		Username:  client.Username,
		Data:      data,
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
	code, ok := data["code"].(string)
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
	message, ok := data["message"].(string)
	if !ok {
		h.log.Warn().Msg("Invalid chat message data")
		return
	}

	chatMsg := &models.ChatMessage{
		SessionID: client.SessionID,
		Username:  client.Username,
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
	action, _ := data["action"].(string)
	path, _ := data["path"].(string)

	switch action {
	case "create":
		node := &models.FileTreeNode{
			SessionID:  client.SessionID,
			Path:       path,
			Name:       data["name"].(string),
			IsFolder:   data["is_folder"].(bool),
			ParentPath: data["parent_path"].(string),
			Content:    data["content"].(string),
			CreatedBy:  client.Username,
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
