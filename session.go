package main

import (
	"errors"
	"log"
	"net/http"
)

var AuthError = errors.New("Unauthorized")

func Authorize(r *http.Request) error {
	username := r.FormValue("username")
	user, err := getUser(username)
	if err != nil {
		log.Printf("auth: нет пользователя %q", username)
		return AuthError
	}

	// get the session token from the cookie

	st, err := r.Cookie("session_token")
	if err != nil || st.Value == "" {
		log.Printf("auth: нет куки сессии: %q: %v", username, err)
		return AuthError
	}
	if st.Value != user.SessionToken {
		log.Printf("auth: кука сессии не совпала с %q", username)
		return AuthError
	}

	// get the csrf token from the headers

	csrf := r.Header.Get("X-CSRF-Token")
	if csrf != user.CSRFToken || csrf == "" {
		log.Printf("auth: CSRF не совпал: header=%q (len=%d) stored=%q (len=%d)",
			csrf, len(csrf), user.CSRFToken, len(user.CSRFToken))
		return AuthError
	}

	return nil
}
