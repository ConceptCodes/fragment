package constants

const (
	// Env
	DevEnv   = "development"
	LocalEnv = "local"
	ProdEnv  = "production"

	// Endpoints
	HealthCheckEndpoint   = "/health"
	ReadinessEndpoint     = "/ready"
	IndexViewEndpoint     = "/"
	IdeViewEndpoint       = "/code/{id}"
	NewSessionEndpoint    = "/session"
	SessionEndpoint       = "/session/{id}"
	CreateSessionEndpoint = "/api/session/create"

	TimeFormat = "2006-01-02 15:04:05" // RFC3339
)
