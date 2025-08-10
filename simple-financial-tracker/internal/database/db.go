package database

import (
	"log"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
)

var DB *sqlx.DB

func InitDB() {
	var err error
	DB, err = sqlx.Connect("sqlite3", "./sql.db")
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	createTables()
}

func createTables() {
	assetsTable := `
	CREATE TABLE IF NOT EXISTS assets (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		balance REAL NOT NULL,
		currency TEXT NOT NULL
	);`

	transactionsTable := `
	CREATE TABLE IF NOT EXISTS transactions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		asset_id INTEGER NOT NULL,
		date DATETIME NOT NULL,
		amount REAL NOT NULL,
		comment TEXT,
		FOREIGN KEY (asset_id) REFERENCES assets (id)
	);`

	if _, err := DB.Exec(assetsTable); err != nil {
		log.Fatal("Failed to create assets table:", err)
	}

	if _, err := DB.Exec(transactionsTable); err != nil {
		log.Fatal("Failed to create transactions table:", err)
	}
}

func CloseDB() {
	if DB != nil {
		DB.Close()
	}
}
