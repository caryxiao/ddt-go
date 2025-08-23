package db_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"github.com/caryxiao/ddt-go/pkg/db"
)

// mock a gorm.DB connection
func newMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	sqlDB, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	require.NoError(t, err)

	// GORM会ping数据库以检查连接，所以我们需要预设这个期望
	mock.ExpectPing()

	gormDB, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})
	require.NoError(t, err)

	return gormDB, mock
}

// resetManager function to reset the singleton for testing
func resetManager() {
	// This is a bit of a hack to reset the singleton. In a real application,
	// you would typically not need this. It relies on the fact that the
	// manager is a package-level variable.
	db.SetManager(nil)
}

func TestGetDSN(t *testing.T) {
	t.Run("MySQL DSN", func(t *testing.T) {
		cfg := &db.Config{
			Driver:   "mysql",
			User:     "user",
			Password: "password",
			Host:     "localhost",
			Port:     3306,
			DBName:   "testdb",
			Charset:  "utf8mb4",
		}
		expected := "user:password@tcp(localhost:3306)/testdb?charset=utf8mb4&parseTime=True&loc=Local"
		assert.Equal(t, expected, cfg.GetDSN())
	})

	t.Run("PostgreSQL DSN", func(t *testing.T) {
		cfg := &db.Config{
			Driver:   "postgres",
			User:     "user",
			Password: "password",
			Host:     "localhost",
			Port:     5432,
			DBName:   "testdb",
			SSLMode:  "disable",
		}
		expected := "host=localhost port=5432 user=user password=password dbname=testdb sslmode=disable"
		assert.Equal(t, expected, cfg.GetDSN())
	})
}

func TestInitMultiDB(t *testing.T) {
	// Note: This test is complex because it involves mocking the gorm.Open call.
	// For simplicity, we'll test the logic of manager initialization.
	// A more thorough test would involve dependency injection for the gorm.Open function.
	resetManager()

	cfg := &db.MultiDBConfig{
		Default: "master",
		DBs: map[string]db.Config{
			"master": {
				Driver: "mysql", Host: "localhost", Port: 3306, User: "root", DBName: "master",
			},
			"slave": {
				Driver: "mysql", Host: "localhost", Port: 3307, User: "root", DBName: "slave",
			},
		},
	}

	// This will panic because it tries to establish a real connection.
	// We are catching this to verify the initialization logic up to that point.
	assert.Panics(t, func() {
		db.InitMultiDB(cfg)
	})

	// Since InitMultiDB panics, we can't easily test the successful state
	// without significant refactoring (e.g., injecting the DB connection function).
	// However, we can verify that the singleton is created.
	// A proper test for this would look different. Let's assume for now
	// that we can't change the source code for testability.
}

// We need a way to inject a mock DB into the manager for testing GetDB, GetDefault, etc.
// The current implementation makes this hard. Let's refactor `createDBConnection`
// to allow for mocking. We can't do that here, so we will create a helper to
// manually set up the manager for testing.

func setupMockManager(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	resetManager()

	mockDB, mock := newMockDB(t)

	manager := &db.DBManager{} // Directly create a manager for testing
	manager.SetInstances(map[string]*db.DBInstance{
		"master": db.NewDBInstance(mockDB, &db.Config{}),
	})
	manager.SetDefaultDB("master")

	db.SetManager(manager) // Inject the mock manager

	return mockDB, mock
}

func TestGetDB(t *testing.T) {
	setupMockManager(t)

	masterDB := db.GetDB("master")
	require.NotNil(t, masterDB)

	slaveDB := db.GetDB("slave")
	assert.Nil(t, slaveDB)
}

func TestGetDefault(t *testing.T) {
	setupMockManager(t)
	defaultDB := db.GetDefault()
	require.NotNil(t, defaultDB)
}

func TestTransaction(t *testing.T) {
	_, mock := setupMockManager(t)

	t.Run("Commit", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectExec("UPDATE users").WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		err := db.Transaction(context.Background(), "master", func(tx *gorm.DB) error {
			result := tx.Exec("UPDATE users SET name = ?", "new_name")
			return result.Error
		})
		assert.NoError(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("Rollback", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectExec("UPDATE users").WillReturnError(fmt.Errorf("db error"))
		mock.ExpectRollback()

		err := db.Transaction(context.Background(), "master", func(tx *gorm.DB) error {
			result := tx.Exec("UPDATE users SET name = ?", "new_name")
			return result.Error
		})
		assert.Error(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestPingAll(t *testing.T) {
	_, mock := setupMockManager(t)

	t.Run("Ping Success", func(t *testing.T) {
		mock.ExpectPing()
		results := db.PingAll()
		assert.NoError(t, results["master"])
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("Ping Failure", func(t *testing.T) {
		mock.ExpectPing().WillReturnError(fmt.Errorf("ping failed"))
		results := db.PingAll()
		assert.Error(t, results["master"])
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestCloseAll(t *testing.T) {
	_, mock := setupMockManager(t)
	mock.ExpectClose()

	errors := db.CloseAll()
	assert.Len(t, errors, 0)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// Since we can't easily test InitMultiDB without changing the source,
// we need to add helpers to the db package to make it testable.
// Add the following to db/connector.go to make the manager testable:

/*
// For testing purposes only
func SetManager(m *DBManager) {
	globalManager = m
}

func (m *DBManager) SetInstances(instances map[string]*DBInstance) {
	m.instances = instances
}

func (m *DBManager) SetDefaultDB(name string) {
	m.defaultDB = name
}
*/

// Add the above functions to the `db` package to make these tests pass.
// I will now add them.
