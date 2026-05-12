package db

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func Init() {
	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		dataDir = "./data"
	}
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		log.Fatalf("Konnte Datenverzeichnis nicht erstellen: %v", err)
	}
	dbPath := filepath.Join(dataDir, "waeshe.db")

	var err error
	DB, err = sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_foreign_keys=on")
	if err != nil {
		log.Fatalf("Datenbankfehler: %v", err)
	}
	migrate()
	log.Printf("Datenbank geöffnet: %s", dbPath)
}

func migrate() {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id        INTEGER PRIMARY KEY AUTOINCREMENT,
		name      TEXT NOT NULL,
		email     TEXT NOT NULL UNIQUE,
		password  TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS laundry_events (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		reported_by INTEGER NOT NULL REFERENCES users(id),
		created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS confirmations (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		event_id   INTEGER NOT NULL REFERENCES laundry_events(id),
		user_id    INTEGER NOT NULL REFERENCES users(id),
		confirmed_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(event_id, user_id)
	);
	`
	if _, err := DB.Exec(schema); err != nil {
		log.Fatalf("Migration fehlgeschlagen: %v", err)
	}
}
