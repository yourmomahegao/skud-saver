package database

import (
	"database/sql"
	"fmt"
	"os"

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
		db.Close()
		return nil, err
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
