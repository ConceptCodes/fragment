package migrations

import (
	"gorm.io/gorm"
)

func recordMigration(db *gorm.DB, migrationName string) error {
	sql := `
		INSERT INTO schema_migrations (version) 
		VALUES ($1) 
		ON CONFLICT (version) DO NOTHING;
	`
	return db.Exec(sql, migrationName).Error
}

func removeMigration(db *gorm.DB, migrationName string) error {
	sql := `DELETE FROM schema_migrations WHERE version = $1;`
	return db.Exec(sql, migrationName).Error
}
