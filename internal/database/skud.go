package database

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/denisenkom/go-mssqldb"
)

func ConnectSkud() (*sql.DB, error) {
	host := os.Getenv("SKUD_DATABASE_HOST")
	port := os.Getenv("SKUD_DATABASE_PORT")
	dbname := os.Getenv("SKUD_DATABASE_DB")
	user := os.Getenv("SKUD_DATABASE_USER")
	password := os.Getenv("SKUD_DATABASE_PASSWORD")

	dsn := fmt.Sprintf(
		"sqlserver://%s:%s@%s:%s?database=%s",
		user, password, host, port, dbname,
	)

	db, err := sql.Open("sqlserver", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(time.Minute)

	if err = db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
