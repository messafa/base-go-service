package config

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)


func ConnectDB() *sql.DB {
    connStr := "host=127.0.0.1 port=5432 user=postgres password=admin dbname=testmydb sslmode=disable"
    db, err := sql.Open("postgres", connStr)
    if err != nil {
        log.Fatal(err)
    }
    return db
}