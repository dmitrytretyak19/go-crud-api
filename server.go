package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

var users []User
var nextID = 1

func getUserByID(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) != 3 {
		http.Error(w, "Неверный формат URL", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(parts[2])
	if err != nil {
		http.Error(w, "ID должен быть числом", http.StatusBadRequest)
		return
	}

	for _, user := range users {
		if user.ID == id {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(user)
			return
		}
	}

	http.Error(w, "Пользователь не найден", http.StatusNotFound)
}

func createUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Ошибка чтения тела запроса", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var newUser User
	err = json.Unmarshal(body, &newUser)
	if err != nil {
		http.Error(w, "Неверный формат JSON", http.StatusBadRequest)
		return
	}

	newUser.ID = nextID
	nextID++
	users = append(users, newUser)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(users)
}

func getAllUsersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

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
	http.HandleFunc("/users", getAllUsersHandler)
	http.HandleFunc("/users/create", createUserHandler)
	http.HandleFunc("/users/", getUserByID)

	fmt.Print("Сервер запущен на http:/localhost:8080")
	http.ListenAndServe(":8080", nil)
}
