package db

import (
	"errors"
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type SSLMode string

var Todo *sqlx.DB

const (
	SSLModeDisabled SSLMode = "disable"
	SSLModeEnabled  SSLMode = "enable"
)

//connect -ping-save globlly-run migrations

func CreateAndMigrate(host, port, user, password, dbname string, sslmode SSLMode) error {
	connStr := fmt.Sprintf("host =%s port = %s user =%s password =%s dbname =%s sslmode=%s ", host, port, user, password, dbname, sslmode)
	DataBase, err := sqlx.Open("postgres", connStr)
	if err != nil {
		return err
	}
	err = DataBase.Ping() //testing
	if err != nil {
		return err
	}
	Todo = DataBase
	return migrateUp(DataBase)
}
func migrateUp(db *sqlx.DB) error {
	driver, err := postgres.WithInstance(db.DB, &postgres.Config{})
	if err != nil {
		return err
	}
	m, err := migrate.NewWithDatabaseInstance(
		"file://db/migrations",
		"postgres", driver)

	if err != nil {
		return err
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}

	log.Print("Migration successful")

	return nil
}
