package migrations

import (
	"fmt"
	"log"
	"sort"

	"gorm.io/gorm"
)

type Migration interface {
	Up(db *gorm.DB) error
	Down(db *gorm.DB) error
}

type Migrator struct {
	db         *gorm.DB
	migrations map[string]Migration
}

func NewMigrator(db *gorm.DB) *Migrator {
	return &Migrator{
		db:         db,
		migrations: make(map[string]Migration),
	}
}

func (m *Migrator) AddMigration(name string, migration Migration) {
	m.migrations[name] = migration
}

func (m *Migrator) registerMigrations() {
	m.AddMigration("0001_add_ot_documents", &Migration0001{})
	m.AddMigration("0002_add_ot_operations", &Migration0002{})
	m.AddMigration("0003_add_user_presence", &Migration0003{})
}

func (m *Migrator) initSchemaMigrationsTable() error {
	sql := `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		);
	`
	return m.db.Exec(sql).Error
}

func (m *Migrator) getAppliedMigrations() ([]string, error) {
	var versions []string
	err := m.db.Table("schema_migrations").Pluck("version", &versions).Error
	return versions, err
}

func (m *Migrator) getSortedMigrationNames() []string {
	var names []string
	for name := range m.migrations {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func (m *Migrator) Up() error {
	if err := m.initSchemaMigrationsTable(); err != nil {
		return fmt.Errorf("failed to initialize schema migrations table: %w", err)
	}

	m.registerMigrations()

	applied, err := m.getAppliedMigrations()
	if err != nil {
		return fmt.Errorf("failed to get applied migrations: %w", err)
	}

	appliedMap := make(map[string]bool)
	for _, version := range applied {
		appliedMap[version] = true
	}

	sortedMigrations := m.getSortedMigrationNames()

	for _, name := range sortedMigrations {
		if !appliedMap[name] {
			migration := m.migrations[name]
			log.Printf("Applying migration: %s", name)

			if err := migration.Up(m.db); err != nil {
				return fmt.Errorf("failed to apply migration %s: %w", name, err)
			}

			log.Printf("Applied migration: %s", name)
		} else {
			log.Printf("Migration already applied: %s", name)
		}
	}

	log.Println("All migrations applied successfully")
	return nil
}

func (m *Migrator) Down(steps int) error {
	if err := m.initSchemaMigrationsTable(); err != nil {
		return fmt.Errorf("failed to initialize schema migrations table: %w", err)
	}

	m.registerMigrations()

	applied, err := m.getAppliedMigrations()
	if err != nil {
		return fmt.Errorf("failed to get applied migrations: %w", err)
	}

	if len(applied) == 0 {
		log.Println("No migrations to rollback")
		return nil
	}

	sort.Sort(sort.Reverse(sort.StringSlice(applied)))

	toRollback := applied
	if steps > 0 && steps < len(applied) {
		toRollback = applied[:steps]
	}

	for _, name := range toRollback {
		migration, exists := m.migrations[name]
		if !exists {
			log.Printf("Migration %s not found for rollback, skipping", name)
			continue
		}

		log.Printf("Rolling back migration: %s", name)

		if err := migration.Down(m.db); err != nil {
			return fmt.Errorf("failed to rollback migration %s: %w", name, err)
		}

		log.Printf("Rolled back migration: %s", name)
	}

	log.Printf("Rolled back %d migration(s)", len(toRollback))
	return nil
}

func (m *Migrator) Status() error {
	if err := m.initSchemaMigrationsTable(); err != nil {
		return fmt.Errorf("failed to initialize schema migrations table: %w", err)
	}

	m.registerMigrations()

	applied, err := m.getAppliedMigrations()
	if err != nil {
		return fmt.Errorf("failed to get applied migrations: %w", err)
	}

	appliedMap := make(map[string]bool)
	for _, version := range applied {
		appliedMap[version] = true
	}

	sortedMigrations := m.getSortedMigrationNames()

	fmt.Println("Migration Status:")
	fmt.Println("=================")

	for _, name := range sortedMigrations {
		status := "PENDING"
		if appliedMap[name] {
			status = "APPLIED"
		}
		fmt.Printf("%-30s %s\n", name, status)
	}

	fmt.Printf("\nTotal: %d applied, %d pending\n", len(applied), len(sortedMigrations)-len(applied))
	return nil
}
