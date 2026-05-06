package repository

import (
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/conceptcodes/fragment-go/internal/models"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestGormSessionRepository_Create(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
		assert.NoError(t, err)
		defer db.Close()

		gormDB, err := gorm.Open(postgres.New(postgres.Config{
			Conn: db,
		}), &gorm.Config{})
		assert.NoError(t, err)

		repo := NewSessionRepository(gormDB)

		session := &models.Session{
			IPAddress:    "192.168.1.1",
			UserAgent:    "test-agent",
			SessionID:    "abc-123",
			Language:     "go",
			Code:         "package main",
			ExpiresAt:    time.Now().Add(7 * 24 * time.Hour),
			IsActive:     true,
			CurrentUsers: 1,
		}

		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO "sessions" \("created_at","updated_at","deleted_at","ip_address","user_agent","guests","session_id","language","code","expires_at","is_active","current_users"\) VALUES \(\$1,\$2,\$3,\$4,\$5,\(NULL\),\$6,\$7,\$8,\$9,\$10,\$11\) RETURNING "id"`).
			WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), nil, session.IPAddress, session.UserAgent, session.SessionID, session.Language, session.Code, session.ExpiresAt, session.IsActive, session.CurrentUsers).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
		mock.ExpectCommit()

		err = repo.Create(session)
		assert.NoError(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
		assert.Equal(t, uint(1), session.ID)
	})

	t.Run("error", func(t *testing.T) {
		db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
		assert.NoError(t, err)
		defer db.Close()

		gormDB, err := gorm.Open(postgres.New(postgres.Config{
			Conn: db,
		}), &gorm.Config{})
		assert.NoError(t, err)

		repo := NewSessionRepository(gormDB)

		session := &models.Session{
			IPAddress: "192.168.1.1",
			UserAgent: "test-agent",
			SessionID: "abc-123",
			Language:  "go",
			Code:      "package main",
			ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
			IsActive:  true,
		}

		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO "sessions" \("created_at","updated_at","deleted_at","ip_address","user_agent","guests","session_id","language","code","expires_at","is_active","current_users"\) VALUES \(\$1,\$2,\$3,\$4,\$5,\(NULL\),\$6,\$7,\$8,\$9,\$10,\$11\) RETURNING "id"`).
			WillReturnError(assert.AnError)
		mock.ExpectRollback()

		err = repo.Create(session)
		assert.Error(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGormSessionRepository_Count(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	assert.NoError(t, err)
	defer db.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	assert.NoError(t, err)

	repo := NewSessionRepository(gormDB)

	t.Run("success", func(t *testing.T) {
		mock.ExpectQuery(`SELECT count\(\*\) FROM "sessions" WHERE "sessions"\."deleted_at" IS NULL`).
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(5))

		count, err := repo.Count()
		assert.NoError(t, err)
		assert.Equal(t, int64(5), count)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("error", func(t *testing.T) {
		mock.ExpectQuery(`SELECT count\(\*\) FROM "sessions" WHERE "sessions"\."deleted_at" IS NULL`).
			WillReturnError(assert.AnError)

		count, err := repo.Count()
		assert.Error(t, err)
		assert.Equal(t, int64(0), count)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGormSessionRepository_FindByID(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	assert.NoError(t, err)
	defer db.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	assert.NoError(t, err)

	repo := NewSessionRepository(gormDB)

	t.Run("success", func(t *testing.T) {
		mock.ExpectQuery(`SELECT \* FROM "sessions" WHERE id = \$1 AND "sessions"\."deleted_at" IS NULL ORDER BY "sessions"\."id" LIMIT \$2`).
			WithArgs("1", 1).
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "created_at", "updated_at", "deleted_at", "ip_address", "user_agent",
				"guests", "session_id", "language", "code", "expires_at", "is_active", "current_users",
			}).AddRow(
				uint(1), time.Now(), time.Now(), nil, "192.168.1.1", "test-agent",
				nil, "abc-123", "go", "package main", time.Now().Add(24*time.Hour), true, 1,
			))

		session, err := repo.FindByID("1")
		assert.NoError(t, err)
		assert.NotNil(t, session)
		assert.Equal(t, uint(1), session.ID)
		assert.Equal(t, "192.168.1.1", session.IPAddress)
		assert.Equal(t, "abc-123", session.SessionID)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("not found", func(t *testing.T) {
		mock.ExpectQuery(`SELECT \* FROM "sessions" WHERE id = \$1 AND "sessions"\."deleted_at" IS NULL ORDER BY "sessions"\."id" LIMIT \$2`).
			WithArgs("999", 1).
			WillReturnError(gorm.ErrRecordNotFound)

		session, err := repo.FindByID("999")
		assert.Error(t, err)
		assert.Nil(t, session)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGormSessionRepository_FindBySessionID(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	assert.NoError(t, err)
	defer db.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	assert.NoError(t, err)

	repo := NewSessionRepository(gormDB)

	t.Run("success", func(t *testing.T) {
		mock.ExpectQuery(`SELECT \* FROM "sessions" WHERE session_id = \$1 AND "sessions"\."deleted_at" IS NULL ORDER BY "sessions"\."id" LIMIT \$2`).
			WithArgs("xyz-789", 1).
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "created_at", "updated_at", "deleted_at", "ip_address", "user_agent",
				"guests", "session_id", "language", "code", "expires_at", "is_active", "current_users",
			}).AddRow(
				uint(2), time.Now(), time.Now(), nil, "10.0.0.1", "chrome",
				nil, "xyz-789", "typescript", "console.log('test')", time.Now().Add(24*time.Hour), true, 2,
			))

		session, err := repo.FindBySessionID("xyz-789")
		assert.NoError(t, err)
		assert.NotNil(t, session)
		assert.Equal(t, uint(2), session.ID)
		assert.Equal(t, "xyz-789", session.SessionID)
		assert.Equal(t, "typescript", session.Language)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("not found", func(t *testing.T) {
		mock.ExpectQuery(`SELECT \* FROM "sessions" WHERE session_id = \$1 AND "sessions"\."deleted_at" IS NULL ORDER BY "sessions"\."id" LIMIT \$2`).
			WithArgs("invalid-id", 1).
			WillReturnError(gorm.ErrRecordNotFound)

		session, err := repo.FindBySessionID("invalid-id")
		assert.Error(t, err)
		assert.Nil(t, session)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGormSessionRepository_CountByIpAddress(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	assert.NoError(t, err)
	defer db.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	assert.NoError(t, err)

	repo := NewSessionRepository(gormDB)

	t.Run("success", func(t *testing.T) {
		mock.ExpectQuery(`SELECT COUNT\(DISTINCT\("ip_address"\)\) FROM "sessions" WHERE "sessions"\."deleted_at" IS NULL`).
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))

		count, err := repo.CountByIpAddress()
		assert.NoError(t, err)
		assert.Equal(t, int64(3), count)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("error", func(t *testing.T) {
		mock.ExpectQuery(`SELECT COUNT\(DISTINCT\("ip_address"\)\) FROM "sessions" WHERE "sessions"\."deleted_at" IS NULL`).
			WillReturnError(assert.AnError)

		count, err := repo.CountByIpAddress()
		assert.Error(t, err)
		assert.Equal(t, int64(0), count)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGormSessionRepository_GetAll(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	assert.NoError(t, err)
	defer db.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	assert.NoError(t, err)

	repo := NewSessionRepository(gormDB)

	t.Run("success", func(t *testing.T) {
		now := time.Now()
		expiresAt := now.Add(24 * time.Hour)

		rows := sqlmock.NewRows([]string{
			"id", "created_at", "updated_at", "deleted_at", "ip_address", "user_agent",
			"guests", "session_id", "language", "code", "expires_at", "is_active", "current_users",
		}).
			AddRow(
				uint(1), now, now, nil, "192.168.1.1", "test-agent",
				nil, "session-1", "go", "package main", expiresAt, true, 1,
			).
			AddRow(
				uint(2), now, now, nil, "10.0.0.1", "chrome",
				nil, "session-2", "typescript", "console.log('test')", expiresAt, true, 2,
			)

		mock.ExpectQuery(`SELECT \* FROM "sessions" WHERE "sessions"\."deleted_at" IS NULL ORDER BY created_at desc`).
			WillReturnRows(rows)

		sessions, err := repo.GetAll()
		assert.NoError(t, err)
		assert.Len(t, sessions, 2)
		assert.Equal(t, uint(1), sessions[0].ID)
		assert.Equal(t, uint(2), sessions[1].ID)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("error", func(t *testing.T) {
		mock.ExpectQuery(`SELECT \* FROM "sessions" WHERE "sessions"\."deleted_at" IS NULL ORDER BY created_at desc`).
			WillReturnError(assert.AnError)

		sessions, err := repo.GetAll()
		assert.Error(t, err)
		assert.Nil(t, sessions)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGormSessionRepository_DeleteByIP(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	assert.NoError(t, err)
	defer db.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	assert.NoError(t, err)

	repo := NewSessionRepository(gormDB)

	t.Run("success", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectExec(`UPDATE "sessions" SET "deleted_at"=\$1 WHERE ip_address = \$2 AND "sessions"\."deleted_at" IS NULL`).
			WithArgs(sqlmock.AnyArg(), "192.168.1.1").
			WillReturnResult(sqlmock.NewResult(0, 2))
		mock.ExpectCommit()

		err = repo.DeleteByIP("192.168.1.1")
		assert.NoError(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("error", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectExec(`UPDATE "sessions" SET "deleted_at"=\$1 WHERE ip_address = \$2 AND "sessions"\."deleted_at" IS NULL`).
			WithArgs(sqlmock.AnyArg(), "invalid-ip").
			WillReturnError(assert.AnError)
		mock.ExpectRollback()

		err = repo.DeleteByIP("invalid-ip")
		assert.Error(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}
