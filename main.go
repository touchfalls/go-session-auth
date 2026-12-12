package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"
)

type Login struct {
	HashedPassword string
	SessionToken   string
	CSRFToken      string
}


func main() {
	if err := initDB(); err != nil {
		log.Fatal("не смог открыть базу: ", err)
	}
	defer db.Close()
	http.HandleFunc("/register", register)
	http.HandleFunc("/login", login)
	http.HandleFunc("/logout", logout)
	http.HandleFunc("/protected", protected)
	fmt.Println("Secure login portal running...")
	http.ListenAndServe(":8080", nil)

}

func register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		err := http.StatusMethodNotAllowed
		http.Error(w, "invalid method", err)
		return
	}
	username := r.FormValue("username")
	password := r.FormValue("password")
	if len(username) < 8 || len(password) < 8 {
		err := http.StatusNotAcceptable
		http.Error(w, "invalid username/password", err)
		return
	}
	_, err := getUser(username)
	if err == nil {
		http.Error(w, "user already exists", http.StatusConflict)
		return
	}
	if err != sql.ErrNoRows {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}

	hashedPassword, _ := hashPassword(password)
	_, err = db.Exec(
		`INSERT INTO users (username, hashed_password) VALUES (?, ?)`,
		username, hashedPassword,
	)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}

	fmt.Fprintln(w, "user registered successfully!")

}
func login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		err := http.StatusMethodNotAllowed
		http.Error(w, "invalid request method", err)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")
	user, err := getUser(username)
	if err != nil || !checkPasswordHash(password, user.HashedPassword) {
		http.Error(w, "invalid username or password", http.StatusUnauthorized)
		return
	}

	sessionToken := generateToken(32)
	csrfToken := generateToken(32)
	// set session cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    sessionToken,
		Expires:  time.Now().Add(48 * time.Hour),
		HttpOnly: true,
	})

	// set csrf token in the cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "csrf_token",
		Value:    csrfToken,
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: false, // needs to be accessible to the client-side
	})

	_, err = db.Exec(
		`UPDATE users SET session_token = ?, csrf_token = ? WHERE username = ?`,
		sessionToken, csrfToken, username,
	)

	fmt.Fprintln(w, "login successful!")

}
func protected(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		er := http.StatusMethodNotAllowed
		http.Error(w, "invalid method", er)
		return
	}

	if err := Authorize(r); err != nil {
		er := http.StatusUnauthorized
		http.Error(w, "Unauthorized", er)
		return
	}
	username := r.FormValue("username")
	fmt.Fprintf(w, "CSRF validation successful! Welcome %s", username)

}
func logout(w http.ResponseWriter, r *http.Request){
	if err := Authorize(r); err != nil {
		er := http.StatusUnauthorized
		http.Error(w, "Unauthorized", er)
		return
	}
	// clear cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Expires:  time.Now().Add(-time.Hour),
		HttpOnly: true,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     "csrf_token",
		Value:    "",
		Expires:  time.Now().Add(-time.Hour),
		HttpOnly: false,
	})

	// clear the token from the database

	username := r.FormValue("username")
	_, err := db.Exec(
		`UPDATE users SET session_token = '', csrf_token = '' WHERE username = ?`,
		username,
	)
	if err != nil {
		log.Printf("logout: не удалось очистить токены: %v", err)
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	fmt.Fprintln(w, "Logged out successfully!")
}
