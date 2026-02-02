package main

import (
	"fmt"
	"net/http"
)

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

	fmt.Print("Сервер запущен на http:/localhost:8080")
	http.ListenAndServe(":8080", nil)
}
