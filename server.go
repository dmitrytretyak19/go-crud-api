package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func userHandler(w http.ResponseWriter, r *http.Request) {
	user := User{
		ID:     1,
		Name:   "Иван",
		Email:  "ivan@example.com",
		Active: true,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func Homehandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Главная страница")
}

func Hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Привет из /hello!")
}
func Statushandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Все работает отлично!")
}

func main() {
	http.HandleFunc("/", Homehandler)
	http.HandleFunc("/hello", Hellohandler)
	http.HandleFunc("/status", Statushandler)
	http.HandleFunc("/user", userHandler)

	fmt.Print("Сервер запущен на http:/localhost:8080")
	http.ListenAndServe(":8080", nil)
}
