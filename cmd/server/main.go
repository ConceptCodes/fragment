package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/conceptcodes/fragment-go/config"
	"github.com/conceptcodes/fragment-go/internal/constants"
	handlers "github.com/conceptcodes/fragment-go/internal/handler"
	"github.com/conceptcodes/fragment-go/internal/middleware"
	"github.com/conceptcodes/fragment-go/internal/repository"
	"github.com/conceptcodes/fragment-go/internal/websocket"
	"github.com/gorilla/mux"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type Api struct {
	cfg             *config.Config
	log             *zerolog.Logger
	db              *gorm.DB
	sessionRepo     repository.SessionRepository
	chatRepo        repository.ChatRepository
	codeVersionRepo repository.CodeVersionRepository
	terminalCmdRepo repository.TerminalCommandRepository
	fileTreeRepo    repository.FileTreeRepository
	ideStateRepo    repository.IDEStateRepository
	eventLogRepo    repository.EventLogRepository
	ctx             context.Context
}

func NewApi(
	cfg *config.Config,
	log *zerolog.Logger,
	db *gorm.DB,
	sessionRepo repository.SessionRepository,
	chatRepo repository.ChatRepository,
	codeVersionRepo repository.CodeVersionRepository,
	terminalCmdRepo repository.TerminalCommandRepository,
	fileTreeRepo repository.FileTreeRepository,
	ideStateRepo repository.IDEStateRepository,
	eventLogRepo repository.EventLogRepository,
	ctx context.Context,
) *Api {
	return &Api{
		cfg:             cfg,
		log:             log,
		db:              db,
		sessionRepo:     sessionRepo,
		chatRepo:        chatRepo,
		codeVersionRepo: codeVersionRepo,
		terminalCmdRepo: terminalCmdRepo,
		fileTreeRepo:    fileTreeRepo,
		ideStateRepo:    ideStateRepo,
		eventLogRepo:    eventLogRepo,
		ctx:             ctx,
	}
}

func (a *Api) Start() error {
	router := mux.NewRouter()

	traceMiddleware := middleware.NewTraceRequestMiddleware(a.log)
	router.Use(traceMiddleware.Start)

	// Initialize WebSocket hub
	hub := websocket.NewHub(a.log, a.db)
	go hub.Run()

	viewHandler := handlers.NewViewHandler(
		a.log,
		a.cfg,
		a.sessionRepo,
		a.chatRepo,
		a.codeVersionRepo,
		a.terminalCmdRepo,
		a.fileTreeRepo,
		a.ideStateRepo,
	)
	compileHandler := handlers.NewCompileHandler(a.log)
	wsHandler := websocket.NewWebSocketHandler(a.log, hub, a.db)
	sessionStateHandler := handlers.NewSessionStateHandler(a.log, a.db)

	router.HandleFunc(constants.IndexViewEndpoint, viewHandler.GetHomeHandler).Methods(http.MethodGet)
	router.HandleFunc(constants.IdeViewEndpoint, viewHandler.GetIdeHandler).Methods(http.MethodGet)

	// Create SessionHandler
	sessionHandler := handlers.NewSessionHandler(a.log, a.sessionRepo)
	router.HandleFunc(constants.NewSessionEndpoint, sessionHandler.CreateSession).Methods(http.MethodPost)

	// WebSocket connection
	router.HandleFunc("/ws", wsHandler.HandleWebSocket)

	// API endpoints
	router.HandleFunc("/api/compile", compileHandler.CompileToWasm).Methods(http.MethodPost)
	router.HandleFunc("/api/session/{id}/state", sessionStateHandler.GetSessionState).Methods(http.MethodGet)
	router.HandleFunc("/api/session/{id}/versions", sessionStateHandler.GetVersionHistory).Methods(http.MethodGet)

	router.NotFoundHandler = http.HandlerFunc(viewHandler.Get404Handler)

	router.PathPrefix("/public/").Handler(
		http.StripPrefix("/public/", http.FileServer(http.Dir("public"))),
	)

	srv := &http.Server{
		Handler:      router,
		Addr:         fmt.Sprintf("%s:%s", a.cfg.Host, a.cfg.Port),
		WriteTimeout: time.Duration(a.cfg.Timeout) * time.Second,
		ReadTimeout:  time.Duration(a.cfg.Timeout) * time.Second,
	}

	a.log.Info().Msgf("Starting API server at %s:%s", a.cfg.Host, a.cfg.Port)
	return srv.ListenAndServe()
}
