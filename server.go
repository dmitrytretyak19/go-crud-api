package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

	_ "github.com/lib/pq"
)

var users []User
var nextID = 1

func getUserByID(w http.ResponseWriter, r *http.Request, db *sql.DB) {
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

	var user User
	query := "SELECT id, name, email, active FROM users WHERE id = $1"
	err = db.QueryRow(query, id).Scan(&user.ID, &user.Name, &user.Email, &user.Active)

	if err == sql.ErrNoRows {
		http.Error(w, "Пользователь не найден", http.StatusNotFound)
		return
	}

	if err != nil {
		log.Printf("Ошибка при получении пользователя %d: %v", id, err)
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func createUserHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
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

	query := "INSERT INTO users (name, email, active) VALUES ($1, $2, $3) RETURNING id"
	err = db.QueryRow(query, newUser.Name, newUser.Email, newUser.Active).Scan(&newUser.ID)
	if err != nil {
		log.Printf("Ошибка БД при INSERT: %v", err)
		http.Error(w, "Ошибка сохранения в БД", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newUser)
}

func getAllUsersHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {

	rows, err := db.Query("SELECT id, name, email, active FROM users")
	if err != nil {

		log.Printf("Ошибка при запросе всех пользователей: %v", err)
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var users []User

	for rows.Next() {
		var u User
		err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Active)
		if err != nil {
			log.Printf("Ошибка при чтении строки: %v", err)
			http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
			return
		}
		users = append(users, u)
	}

	if err = rows.Err(); err != nil {
		log.Printf("Ошибка после завершения перебора: %v", err)
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func updateUserHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	if r.Method != http.MethodPut {
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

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

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Ошибка чтения тела запроса", http.StatusBadRequest)
		return
	}

	var updateUser User
	err = json.Unmarshal(body, &updateUser)
	if err != nil {
		http.Error(w, "Неверный формат JSON", http.StatusBadRequest)
		return
	}
	query := "UPDATE users SET name = $1, email = $2, active = $3 WHERE id = $4"
	result, err := db.Exec(query, updateUser.Name, updateUser.Email, updateUser.Active, id)
	if err != nil {
		log.Printf("Ошибка при обновлении пользователя %d: %v", id, err)
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("Не удалось получить количество измененных строк :%v", err)
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}

	if rowsAffected == 0 {
		http.Error(w, "Пользователь не найден", http.StatusNotFound)
		return
	}

	var user User
	err = db.QueryRow("SELECT id, name, email, active FROM users WHERE id = $1", id).
		Scan(&user.ID, &user.Name, &user.Email, &user.Active)
	if err != nil {
		log.Printf("Ошибка при повторном чтении пользователя %d: %v", id, err)
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func deleteUserHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Метод не разрешён", http.StatusMethodNotAllowed)
		return
	}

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

	// Выполняем DELETE
	query := "DELETE FROM users WHERE id = $1"
	result, err := db.Exec(query, id)
	if err != nil {
		log.Printf("Ошибка при удалении пользователя %d: %v", id, err)
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("Не удалось получить количество удалённых строк: %v", err)
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}

	if rowsAffected == 0 {
		http.Error(w, "Пользователь не найден", http.StatusNotFound)
		return
	}

	// Успешное удаление — возвращаем 204 No Content
	w.WriteHeader(http.StatusNoContent)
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

	dsn := "host=db user=postgres password=postgres dbname=go_training sslmode=disable"
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("Не удалось подключиться к БД:", err)
	}
	defer db.Close()

	// Проверка подключения
	if err = db.Ping(); err != nil {
		log.Fatal("Не удалось пинговать БД", err)
	}
	fmt.Println("✅ Подключение к PostgreSQL установлено")

	//Таблица
	createTable := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		name TEXT NOT NULL,
		email TEXT NOT NULL,
		active BOOLEAN NOT NULL DEFAULT true
	);
	`

	_, err = db.Exec(createTable)
	if err != nil {
		log.Fatal("Не удалось создать таблицу:", err)
	}
	fmt.Println("✅ Таблица users создана")

	http.HandleFunc("/", Homehandler)
	http.HandleFunc("/hello", Hellohandler)
	http.HandleFunc("/status", Statushandler)
	http.HandleFunc("/user", userHandler)
	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		getAllUsersHandler(w, r, db)
	})
	http.HandleFunc("/users/create", func(w http.ResponseWriter, r *http.Request) {
		createUserHandler(w, r, db)
	})
	http.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			getUserByID(w, r, db)
		case http.MethodPut:
			updateUserHandler(w, r, db)
		case http.MethodDelete:
			deleteUserHandler(w, r, db)
		default:
			http.Error(w, "Метод не разрешён", http.StatusMethodNotAllowed)
		}
	})
	fmt.Println("Сервер запущен на http:/localhost:8080")
	http.ListenAndServe(":8080", nil)
}
