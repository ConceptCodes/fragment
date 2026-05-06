package migrations

import (
	"gorm.io/gorm"
)

type Migration0001 struct{}

func (m Migration0001) Up(db *gorm.DB) error {
	sql := `
		CREATE TABLE IF NOT EXISTS ot_documents (
			id SERIAL PRIMARY KEY,
			session_id VARCHAR(255) NOT NULL,
			yjs_state BYTEA NOT NULL,
			version INTEGER NOT NULL DEFAULT 0,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);

		CREATE INDEX IF NOT EXISTS idx_ot_documents_session_id ON ot_documents(session_id);
		CREATE INDEX IF NOT EXISTS idx_ot_documents_session_version ON ot_documents(session_id, version);
		CREATE UNIQUE INDEX IF NOT EXISTS idx_ot_documents_unique_session_version ON ot_documents(session_id, version);
	`

	if err := db.Exec(sql).Error; err != nil {
		return err
	}

	return recordMigration(db, "0001_add_ot_documents")
}

func (m Migration0001) Down(db *gorm.DB) error {
	sql := `DROP TABLE IF EXISTS ot_documents CASCADE;`
	if err := db.Exec(sql).Error; err != nil {
		return err
	}

	return removeMigration(db, "0001_add_ot_documents")
}
