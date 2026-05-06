package migrations

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMigration0001_Structure(t *testing.T) {
	migration := &Migration0001{}
	require.NotNil(t, migration)
}

func TestMigration0002_Structure(t *testing.T) {
	migration := &Migration0002{}
	require.NotNil(t, migration)
}

func TestMigration0003_Structure(t *testing.T) {
	migration := &Migration0003{}
	require.NotNil(t, migration)
}

func TestMigrator_Creation(t *testing.T) {
	migrator := NewMigrator(nil)
	require.NotNil(t, migrator)
}

func TestMigrator_RegisterMigrations(t *testing.T) {
	migrator := NewMigrator(nil)
	migrator.registerMigrations()

	migrationNames := migrator.getSortedMigrationNames()
	expectedNames := []string{"0001_add_ot_documents", "0002_add_ot_operations", "0003_add_user_presence"}

	require.Equal(t, expectedNames, migrationNames)
}

func TestHelperFunctions(t *testing.T) {
	require.NotNil(t, recordMigration)
	require.NotNil(t, removeMigration)
}
