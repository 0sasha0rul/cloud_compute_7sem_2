package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	db, err := sql.Open("sqlite3", "counter.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS counter (id INTEGER PRIMARY KEY, value INTEGER NOT NULL);
		INSERT OR IGNORE INTO counter VALUES (1, 0);
	`)
	if err != nil {
		log.Fatal(err)
	}

	handle := func(query string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			var value int
			if err := db.QueryRowContext(r.Context(), query).Scan(&value); err != nil {
				log.Print(err)
				http.Error(w, "database error", http.StatusInternalServerError)
				return
			}
			fmt.Fprintln(w, value)
		}
	}

	http.HandleFunc("GET /{$}", handle("SELECT value FROM counter WHERE id = 1"))
	http.HandleFunc("POST /add", handle("UPDATE counter SET value = value + 1 WHERE id = 1 RETURNING value"))
	log.Fatal(http.ListenAndServe(":8080", nil))
}
