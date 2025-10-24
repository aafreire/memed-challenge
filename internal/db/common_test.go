package db

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestDBCommon_IsDBReady(t *testing.T) {
	t.Run("Database is ready - successful connection", func(t *testing.T) {
		mockDB, mock, err := sqlmock.New()
		assert.NoError(t, err)
		defer mockDB.Close()

		mock.ExpectQuery("SELECT 1").
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

		dialector := postgres.New(postgres.Config{
			Conn:       mockDB,
			DriverName: "postgres",
		})
		gormDB, err := gorm.Open(dialector, &gorm.Config{})
		assert.NoError(t, err)

		dbCommon := NewDBCommon(gormDB)

		result := dbCommon.IsDBReady()

		assert.True(t, result, "Database should be ready when query returns 1")
		assert.NoError(t, mock.ExpectationsWereMet(), "All mock expectations should be met")
	})

	t.Run("Database is not ready - query returns 0", func(t *testing.T) {
		mockDB, mock, err := sqlmock.New()
		assert.NoError(t, err)
		defer mockDB.Close()

		mock.ExpectQuery("SELECT 1").
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

		dialector := postgres.New(postgres.Config{
			Conn:       mockDB,
			DriverName: "postgres",
		})
		gormDB, err := gorm.Open(dialector, &gorm.Config{})
		assert.NoError(t, err)

		dbCommon := NewDBCommon(gormDB)

		result := dbCommon.IsDBReady()

		assert.False(t, result, "Database should not be ready when query returns 0")
		assert.NoError(t, mock.ExpectationsWereMet(), "All mock expectations should be met")
	})

	t.Run("Database error - query fails", func(t *testing.T) {
		mockDB, mock, err := sqlmock.New()
		assert.NoError(t, err)
		defer mockDB.Close()

		mock.ExpectQuery("SELECT 1").
			WillReturnError(errors.New("connection refused"))

		dialector := postgres.New(postgres.Config{
			Conn:       mockDB,
			DriverName: "postgres",
		})
		gormDB, err := gorm.Open(dialector, &gorm.Config{})
		assert.NoError(t, err)

		dbCommon := NewDBCommon(gormDB)

		result := dbCommon.IsDBReady()

		assert.False(t, result, "Database should not be ready when query fails")
		assert.NoError(t, mock.ExpectationsWereMet(), "All mock expectations should be met")
	})

	t.Run("Database error - no rows returned", func(t *testing.T) {
		mockDB, mock, err := sqlmock.New()
		assert.NoError(t, err)
		defer mockDB.Close()

		mock.ExpectQuery("SELECT 1").
			WillReturnRows(sqlmock.NewRows([]string{"count"}))

		dialector := postgres.New(postgres.Config{
			Conn:       mockDB,
			DriverName: "postgres",
		})
		gormDB, err := gorm.Open(dialector, &gorm.Config{})
		assert.NoError(t, err)

		dbCommon := NewDBCommon(gormDB)

		result := dbCommon.IsDBReady()

		assert.False(t, result, "Database should not be ready when no rows are returned")
		assert.NoError(t, mock.ExpectationsWereMet(), "All mock expectations should be met")
	})
}
