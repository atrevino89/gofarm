package handler

import (
	"fmt"
	"strings"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"net/http"
)

type User struct {
	ID       string
	Name     string
	Email    string
	Password string
}

type UserResponse struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type CreateUserRequest struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

var repository UserRepository

func Users(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Aqui andamos")
	switch r.Method {
	case http.MethodGet:
		url := strings.Split(r.URL.Path, "/")
		fmt.Println("aqui aqui es")
		fmt.Println(url)
		if len(url) > 2 {
		  GetUserByID(w, r)
		} else {
		  GetUsers(w, r)
			
		}
		
	case http.MethodPost:
		CreateUser(w, r)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

}

func GetUsers(w http.ResponseWriter, r *http.Request) {
	usersResponse := []UserResponse{}

	for _, v := range repository.FindAll() {
		resp := UserResponse{
			ID:    v.ID,
			Name:  v.Name,
			Email: v.Email,
		}
		usersResponse = append(usersResponse, resp)
	}

	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(usersResponse)
}

func GetUserByID(w http.ResponseWriter, r *http.Request) {
	id := strings.Split(r.URL.Path, "/")[2]
	user, found := repository.FindByID(id)
	if !found {
		http.Error(w, "No user found by given ID", http.StatusBadRequest)
		return
	}

	resp := UserResponse {
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}
	
	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	var input CreateUserRequest

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := validateCreateUserRequest(input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	user, err := createUser(input)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	repository.Save(user)

	resp := UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}

	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

func validateCreateUserRequest(req CreateUserRequest) error {
	if req.Name == "" {
		return errors.New("name is empty")
	}
	if req.Email == "" {
		return errors.New("email is empty")
	}
	if req.Password == "" {
		return errors.New("password is empty")

	}
	return nil
}

func createUser(req CreateUserRequest) (User, error) {
	return User{
		ID:    uuid.New().String(),
		Name:  req.Name,
		Email: req.Email,
	}, nil
}
