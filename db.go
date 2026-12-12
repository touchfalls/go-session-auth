package main

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

var db *sql.DB

func initDB() error {
	var err error
	db, err = sql.Open("sqlite", "portal.db")
	if err != nil {
		db.Close()
		return err
	}

	db.SetMaxOpenConns(1)

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (
		username	TEXT PRIMARY KEY,
		hashed_password TEXT NOT NULL,
		session_token TEXT NOT NULL DEFAULT '',
		csrf_token TEXT NOT NULL DEFAULT ''
		)`)
	return err
}

func getUser(username string) (Login, error) {
	var u Login
	err := db.QueryRow(
		`SELECT hashed_password, session_token, csrf_token FROM users WHERE username = ?`,
		username,
	).Scan(&u.HashedPassword, &u.SessionToken, &u.CSRFToken)
	return u, err

}
