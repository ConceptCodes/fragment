package migrations

import (
	"gorm.io/gorm"
)

type Migration0002 struct{}

func (m Migration0002) Up(db *gorm.DB) error {
	sql := `
		CREATE TABLE IF NOT EXISTS ot_operations (
			id SERIAL PRIMARY KEY,
			session_id VARCHAR(255) NOT NULL,
			document_id INTEGER REFERENCES ot_documents(id) ON DELETE CASCADE,
			operation_data BYTEA NOT NULL,
			operation_type VARCHAR(50) NOT NULL,
			author_id VARCHAR(255) NOT NULL,
			version INTEGER NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);

		CREATE INDEX IF NOT EXISTS idx_ot_operations_session_id ON ot_operations(session_id);
		CREATE INDEX IF NOT EXISTS idx_ot_operations_document_id ON ot_operations(document_id);
		CREATE INDEX IF NOT EXISTS idx_ot_operations_author_id ON ot_operations(author_id);
		CREATE INDEX IF NOT EXISTS idx_ot_operations_version ON ot_operations(session_id, version);
	`

	if err := db.Exec(sql).Error; err != nil {
		return err
	}

	return recordMigration(db, "0002_add_ot_operations")
}

func (m Migration0002) Down(db *gorm.DB) error {
	sql := `DROP TABLE IF EXISTS ot_operations CASCADE;`
	if err := db.Exec(sql).Error; err != nil {
		return err
	}

	return removeMigration(db, "0002_add_ot_operations")
}
