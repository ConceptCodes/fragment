package migrations

import (
	"gorm.io/gorm"
)

type Migration0003 struct{}

func (m Migration0003) Up(db *gorm.DB) error {
	sql := `
		CREATE TABLE IF NOT EXISTS user_presence (
			id SERIAL PRIMARY KEY,
			session_id VARCHAR(255) NOT NULL,
			user_id VARCHAR(255) NOT NULL,
			cursor_position JSONB,
			selection JSONB,
			is_active BOOLEAN DEFAULT true,
			last_seen TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);

		CREATE INDEX IF NOT EXISTS idx_user_presence_session_id ON user_presence(session_id);
		CREATE INDEX IF NOT EXISTS idx_user_presence_user_id ON user_presence(user_id);
		CREATE INDEX IF NOT EXISTS idx_user_presence_active ON user_presence(session_id, is_active);
		CREATE INDEX IF NOT EXISTS idx_user_presence_last_seen ON user_presence(last_seen);

		CREATE UNIQUE INDEX IF NOT EXISTS idx_user_presence_unique_session_user ON user_presence(session_id, user_id);
	`

	if err := db.Exec(sql).Error; err != nil {
		return err
	}

	return recordMigration(db, "0003_add_user_presence")
}

func (m Migration0003) Down(db *gorm.DB) error {
	sql := `DROP TABLE IF EXISTS user_presence CASCADE;`
	if err := db.Exec(sql).Error; err != nil {
		return err
	}

	return removeMigration(db, "0003_add_user_presence")
}
