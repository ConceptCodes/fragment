package api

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
	"github.com/gorilla/mux"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type Api struct {
	cfg          *config.Config
	log          *zerolog.Logger
	db           *gorm.DB
	eventLogRepo repository.EventLogRepository
	ctx          context.Context
}

func NewApi(
	cfg *config.Config,
	log *zerolog.Logger,
	db *gorm.DB,
	eventLogRepo repository.EventLogRepository,
	ctx context.Context,
) *Api {
	return &Api{
		cfg:          cfg,
		log:          log,
		db:           db,
		eventLogRepo: eventLogRepo,
		ctx:          ctx,
	}
}

func (a *Api) Start() error {
	router := mux.NewRouter()

	traceMiddleware := middleware.NewTraceRequestMiddleware(a.log)
	router.Use(traceMiddleware.Start)

	sessionRepo := repository.NewSessionRepository(a.db)
	
	viewHandler := handlers.NewViewHandler(a.log, sessionRepo)

	router.HandleFunc(constants.IndexViewEndpoint, viewHandler.GetHomeHandler).Methods(http.MethodGet)
	router.HandleFunc(constants.IdeViewEndpoint, viewHandler.GetIdeHandler).Methods(http.MethodGet)
	router.HandleFunc(constants.NewSessionEndpoint, viewHandler.NewSessionHandler).Methods(http.MethodPost)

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
