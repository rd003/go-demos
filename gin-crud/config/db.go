package config

import (
	"log"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

var DB *sqlx.DB

func InitDB() {
	var err error
	DB, err = sqlx.Open("sqlite", "./app.db")
	if err != nil {
		log.Fatal("Failed to open DB: ", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal("Failed to open DB:", err)
	}

	createTable()
}

func createTable() {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id        INTEGER PRIMARY KEY AUTOINCREMENT,
		name      TEXT    NOT NULL,
		email     TEXT    NOT NULL UNIQUE,
		age       INTEGER NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`

	if _, err := DB.Exec(query); err != nil {
		log.Fatal("Failed to create table:", err)
	}
}
