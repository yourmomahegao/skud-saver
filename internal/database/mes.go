package database

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/lib/pq"
)

func ConnectMes() (*sql.DB, error) {

	host := os.Getenv("MES_DATABASE_HOST")
	port := os.Getenv("MES_DATABASE_PORT")
	dbname := os.Getenv("MES_DATABASE_DB")
	user := os.Getenv("MES_DATABASE_USER")
	password := os.Getenv("MES_DATABASE_PASSWORD")

	dsn := fmt.Sprintf(
		"host=%s port=%s dbname=%s user=%s password=%s connect_timeout=5",
		host, port, dbname, user, password,
	)

	db, err := sql.Open("postgres", dsn)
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
