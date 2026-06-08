package whatsapp

import (
	"database/sql"
	"fmt"
	"log"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

// InitAppDB creates and prepares the database for application data (chats, contacts)
func InitAppDB() *sql.DB {

	dbPath := filepath.Join(getWakaruDir(), "wakaru_data.db")
	dbURI := fmt.Sprintf("file:%s?_foreign_keys=on&_journal_mode=WAL", dbPath)

	db, err := sql.Open("sqlite3", dbURI)
	if err != nil {
		log.Fatalf("Failed to open application database: %v", err)
	}

	query := `
	CREATE TABLE IF NOT EXISTS contacts (
		jid TEXT PRIMARY KEY,
		name TEXT,
		push_name TEXT
	);

	CREATE TABLE IF NOT EXISTS categories (
		id TEXT PRIMARY KEY,
		name TEXT
	);

	CREATE TABLE IF NOT EXISTS chats (
		jid TEXT PRIMARY KEY,
		name TEXT,
		chat_type TEXT,
		last_message TEXT,
		updated_at INTEGER,
		unread_count INTEGER DEFAULT 0,
		is_hidden BOOLEAN DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS chat_categories (
		chat_jid TEXT,
		category_id TEXT,
		PRIMARY KEY (chat_jid, category_id),
		FOREIGN KEY(chat_jid) REFERENCES chats(jid) ON DELETE CASCADE,
		FOREIGN KEY(category_id) REFERENCES categories(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS messages (
		id TEXT PRIMARY KEY,
		chat_jid TEXT,
		sender_jid TEXT,
		message_text TEXT,
		is_from_me BOOLEAN,
		status TEXT,
		timestamp INTEGER,
		FOREIGN KEY(chat_jid) REFERENCES chats(jid) ON DELETE CASCADE
	);`

	_, err = db.Exec(query)
	if err != nil {
		log.Fatalf("Failed to create tables: %v", err)
	}

	log.Println("[System] Database wakaru_data.db is ready to use!")
	return db
}
