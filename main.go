package main

import (
	"fmt"
	"net/http"
)


type Login struct {
	HashedPassword string
	SessionToken string
	CSRFToken string
}

// Key is the username
var users = map[string]Login{}


func main() {
	http.HandleFunc("/register", register)
	http.HandleFunc("/login", login)
	http.HandleFunc("/logout", logout)
	http.HandleFunc("/protected", protected)
	fmt.Println("Secure login portal running...")
	http.ListenAndServe(":8080", nil)

}

func register(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost {
		err := http.StatusMethodNotAllowed
		http.Error(w, "invalid method", err)
		return
	}
	username := r.FormValue("username")
	password := r.FormValue("password")
	if len(username)<8 || len(password) < 8 {
		err := http.StatusNotAcceptable
		http.Error(w, "invalid username/password", err)
		return
	}

	if _, ok := users[username]; ok {
		err := http.StatusConflict
		http.Error(w, "user already exists", err)
		return
	}

	hashedPassword, _ := hashPassword(password)
	users[username] = Login{
		HashedPassword: hashedPassword,
	}

	fmt.Fprintln(w, "user registered successfully!")


}
func login(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost {
		err := http.StatusMethodNotAllowed
		http.Error(w, "invalid request method", err)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")
	user, ok := users[username]
	if !ok || !checkPasswordHash(password, user.HashedPassword){
		err := http.StatusUnauthorized
		http.Error(w, "invalid username or password", err)
		return
	}

	fmt.Fprintln(w, "login successful!")

}
func logout(w http.ResponseWriter, r *http.Request){}
func protected(w http.ResponseWriter, r *http.Request){}
