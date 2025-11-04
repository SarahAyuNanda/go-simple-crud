package main

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Phone    string `json:"phone"`
}

var users = []User{
	{ID: 1, Username: "sarahayunanda", Email: "sarahayunanda@gmail.com", Name: "Sarah Ayu Nanda", Phone: "081234567890"},
	{ID: 2, Username: "dandunadinugroho", Email: "dandunadinugroho@gmail.com", Name: "Dandun Adi Nugroho", Phone: "081234567890"},
	{ID: 3, Username: "johndoe", Email: "john.doe@example.com", Name: "John Doe", Phone: "081234567890"},
	{ID: 4, Username: "janedoe", Email: "jane.doe@example.com", Name: "Jane Doe", Phone: "081234567890"},
}

func main() {
	router := mux.NewRouter()
	router.HandleFunc("/", homeHandler).Methods("GET")
	router.HandleFunc("/users", getUsers).Methods("GET")
	router.HandleFunc("/users", createUser).Methods("POST")
	http.ListenAndServe(":8080", router)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Welcome to the User Management API"))
}

func getUsers(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(users)
}

func createUser(w http.ResponseWriter, r *http.Request) {
	var newUser User
	err := json.NewDecoder(r.Body).Decode(&newUser)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	newUser.ID = len(users) + 1
	users = append(users, newUser)
	json.NewEncoder(w).Encode(newUser)
}
