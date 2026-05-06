package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/conceptcodes/fragment-go/config"
	"github.com/conceptcodes/fragment-go/internal/constants"
	handlers "github.com/conceptcodes/fragment-go/internal/handler"
	"github.com/conceptcodes/fragment-go/internal/middleware"
	"github.com/conceptcodes/fragment-go/internal/redis"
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
	adminRepo       repository.AdminRepository
	blockedIPRepo   repository.BlockedIPRepository
	ctx             context.Context
	server          *http.Server
	hub             *websocket.Hub
	redisClient     *redis.Client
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
	adminRepo repository.AdminRepository,
	blockedIPRepo repository.BlockedIPRepository,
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
		adminRepo:       adminRepo,
		blockedIPRepo:   blockedIPRepo,
		ctx:             ctx,
	}
}

func (a *Api) Start() error {
	router := mux.NewRouter()

	ipBlockMiddleware := middleware.NewIPBlockMiddleware(a.log, a.blockedIPRepo)
	adminAuthMiddleware := middleware.NewAdminAuthMiddleware(a.log)
	traceMiddleware := middleware.NewTraceRequestMiddleware(a.log)
	securityHeadersMiddleware := middleware.NewSecurityHeadersMiddleware(a.log)
	rateLimiter := middleware.NewPerPathRateLimiter(a.log, a.redisClient)
	userAuthMiddleware := middleware.NewUserAuthMiddleware(a.log, a.sessionRepo, a.db)

	csrfExemptPaths := []string{"/ws"}
	csrfMiddleware := middleware.NewCSRFExemptMiddleware(a.log, csrfExemptPaths)

	router.Use(ipBlockMiddleware.CheckIP)
	router.Use(traceMiddleware.Start)
	router.Use(securityHeadersMiddleware.Apply)
	router.Use(rateLimiter.Limit)
	router.Use(userAuthMiddleware.OptionalAuth)
	router.Use(csrfMiddleware.AddToken)
	router.Use(csrfMiddleware.Protect)

	a.hub = websocket.NewHub(a.log, a.db)
	go a.hub.Run()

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
	wsHandler := websocket.NewWebSocketHandler(a.log, a.hub, a.db, a.sessionRepo)
	sessionStateHandler := handlers.NewSessionStateHandler(a.log, a.db)
	adminHandler := handlers.NewAdminHandler(a.log, a.adminRepo, a.sessionRepo, a.blockedIPRepo, adminAuthMiddleware)
	fileHandler := handlers.NewFileHandler(a.log, a.fileTreeRepo, a.sessionRepo)
	healthHandler := handlers.NewHealthHandler(a.log, a.db)

	router.HandleFunc("/health", healthHandler.HealthHandler).Methods(http.MethodGet)
	router.HandleFunc("/health/live", healthHandler.LivenessHandler).Methods(http.MethodGet)
	router.HandleFunc("/health/ready", healthHandler.ReadinessHandler).Methods(http.MethodGet)

	router.HandleFunc(constants.IndexViewEndpoint, viewHandler.GetHomeHandler).Methods(http.MethodGet)

	sessionHandler := handlers.NewSessionHandler(a.log, a.sessionRepo)
	router.HandleFunc(constants.NewSessionEndpoint, viewHandler.NewSessionHandler).Methods(http.MethodPost)
	router.HandleFunc(constants.CreateSessionEndpoint, sessionHandler.CreateSession).Methods(http.MethodPost)

	sessionRouter := router.PathPrefix("/session/{id}").Subrouter()
	sessionRouter.Use(userAuthMiddleware.SessionAuth)
	sessionRouter.HandleFunc("", sessionHandler.GetSession).Methods(http.MethodGet)

	ideRouter := router.PathPrefix("/ide/{id}").Subrouter()
	ideRouter.Use(userAuthMiddleware.SessionAuth)
	ideRouter.HandleFunc("", viewHandler.GetIdeHandler).Methods(http.MethodGet)

	sessionRouter.HandleFunc("/files", fileHandler.HandleCreateFile).Methods(http.MethodPost)
	sessionRouter.HandleFunc("/files", fileHandler.HandleDeleteFile).Methods(http.MethodDelete)
	sessionRouter.HandleFunc("/files/tree", fileHandler.HandleGetFileTree).Methods(http.MethodGet)

	router.HandleFunc("/admin/login", adminHandler.LoginHandler).Methods(http.MethodGet, http.MethodPost)
	router.HandleFunc("/admin/logout", adminHandler.LogoutHandler).Methods(http.MethodPost)

	adminRouter := router.PathPrefix("/admin").Subrouter()
	adminRouter.Use(adminAuthMiddleware.RequireAdmin)
	adminRouter.HandleFunc("", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther)
	})
	adminRouter.HandleFunc("/dashboard", adminHandler.DashboardHandler).Methods(http.MethodGet)
	adminRouter.HandleFunc("/users", adminHandler.UsersHandler).Methods(http.MethodGet)
	adminRouter.HandleFunc("/users/ban", adminHandler.BanHandler).Methods(http.MethodPost)

	router.HandleFunc("/ws", wsHandler.HandleWebSocket)
	router.HandleFunc("/ws/{id}", wsHandler.HandleWebSocket)

	apiRouter := router.PathPrefix("/api").Subrouter()
	apiRouter.Use(securityHeadersMiddleware.CORS)
	apiRouter.HandleFunc("/session/{id}/state", sessionStateHandler.GetSessionState).Methods(http.MethodGet, http.MethodOptions)
	apiRouter.HandleFunc("/session/{id}/versions", sessionStateHandler.GetVersionHistory).Methods(http.MethodGet, http.MethodOptions)

	router.NotFoundHandler = http.HandlerFunc(viewHandler.Get404Handler)

	router.PathPrefix("/public/").Handler(
		http.StripPrefix("/public/", http.FileServer(http.Dir("public"))),
	)

	a.server = &http.Server{
		Handler:      router,
		Addr:         fmt.Sprintf("%s:%s", a.cfg.Host, a.cfg.Port),
		WriteTimeout: time.Duration(a.cfg.Timeout) * time.Second,
		ReadTimeout:  time.Duration(a.cfg.Timeout) * time.Second,
	}

	a.log.Info().Msgf("Starting API server at %s:%s", a.cfg.Host, a.cfg.Port)
	return a.startWithGracefulShutdown()
}

func (a *Api) SetRedisClient(rc *redis.Client) {
	a.redisClient = rc
	if a.hub != nil {
		a.hub.SetRedisClient(rc)
	}
}

func (a *Api) startWithGracefulShutdown() error {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

	drainingSeconds := 30
	if ds := os.Getenv("RAILWAY_DEPLOYMENT_DRAINING_SECONDS"); ds != "" {
		if parsed, err := strconv.Atoi(ds); err == nil && parsed > 0 {
			drainingSeconds = parsed
		}
	}

	go func() {
		if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			a.log.Error().Err(err).Msg("Server failed to start")
		}
	}()

	<-quit
	a.log.Info().Int("draining_seconds", drainingSeconds).Msg("Draining connections, shutting down")

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(drainingSeconds)*time.Second)
	defer cancel()

	activeConnections := 0
	if a.hub != nil {
		activeConnections = a.hub.GetActiveConnectionCount()
	}
	a.log.Info().Int("active_connections", activeConnections).Msg("Active connections at shutdown")

	if a.hub != nil {
		a.hub.Shutdown()
		a.log.Info().Msg("Hub shutdown initiated")
	}

	if a.hub != nil {
		drained := a.hub.WaitForConnectionsDrained(time.Duration(drainingSeconds) * time.Second)
		if drained {
			a.log.Info().Msg("Connection drain completed")
		} else {
			a.log.Warn().Msg("Connection drain timeout, proceeding with shutdown")
		}
	}

	// Drain in-flight HTTP requests before closing backing resources.
	if err := a.server.Shutdown(ctx); err != nil {
		a.log.Error().Err(err).Msg("Server forced to shutdown")
		return err
	}

	if a.db != nil {
		sqlDB, err := a.db.DB()
		if err == nil {
			a.log.Info().Msg("Flushing database connections")
			sqlDB.Close()
		} else {
			a.log.Error().Err(err).Msg("Failed to get underlying SQL DB for cleanup")
		}
	}

	if a.redisClient != nil {
		a.log.Info().Msg("Closing Redis connections")
		if err := a.redisClient.Close(); err != nil {
			a.log.Error().Err(err).Msg("Failed to close Redis client")
		}
	}

	a.log.Info().Msg("Server gracefully shutdown")
	return nil
}
