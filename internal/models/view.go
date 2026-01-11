package models

type HomeData struct {
	TotalSessions   int64
	TotalDevelopers int64
}

type IdeData struct {
	SessionID  string
	SourceCode string
	Language   string
}
