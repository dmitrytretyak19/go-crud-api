package main

import (
	"fmt"
	"net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Привет из Go-сервера!")
}
func main() {
	http.HandleFunc("/", handler)
	fmt.Print("Сервер запущен на http:/localhost:8080")
	http.ListenAndServe(":8080", nil)
}
