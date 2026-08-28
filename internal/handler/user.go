package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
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

type UpdateUserRequest struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

type CreateUserRequest struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

var repository UserRepository

func Users(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		_, succeed := extractIdFromUrl(r)
		if succeed {
			GetUserByID(w, r)
			return
		}
		GetUsers(w, r)

	case http.MethodPost:
		CreateUser(w, r)

	case http.MethodPut:
		UpdateUser(w, r)

	case http.MethodDelete:
		DeleteUser(w, r)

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

func extractIdFromUrl(r *http.Request) (string, bool) {
	url := strings.Split(r.URL.Path, "/")
	if len(url) == 3 && url[2] != "" {
		return url[2], true
	}
	return "", false
}

func GetUserByID(w http.ResponseWriter, r *http.Request) {
	id, succeed := extractIdFromUrl(r)
	if !succeed {
		http.Error(w, "No ID in the url given", http.StatusBadRequest)
		return
	}

	user, found := repository.FindByID(id)

	if !found {
		http.Error(w, "No user found by given ID", http.StatusNotFound)
		return
	}

	resp := UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}

	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, ok := extractIdFromUrl(r)
	if !ok {
		http.Error(w, "No good url given", http.StatusBadRequest)
		return
	}
	ok = repository.DeleteByID(id)
	if !ok {
		http.Error(w, "There was an error when removing the user", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)

}
func UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := extractIdFromUrl(r)
	if !ok {
		http.Error(w, "No good url given", http.StatusBadRequest)
		return
	}
	var input UpdateUserRequest

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	foundUser, ok := repository.FindByID(id)

	if !ok {
		http.Error(w, "The update of user wasn't successful", http.StatusNotFound)
		return
	}

	user := buildUserToUpdate(foundUser, input)

	updatedUser, ok := repository.UpdateByID(id, user)
	if !ok {
		http.Error(w, "The update of user wasn't successful", http.StatusNotFound)
		return
	}

	resp := UserResponse{
		ID:    updatedUser.ID,
		Name:  updatedUser.Name,
		Email: updatedUser.Email,
	}

	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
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

func buildUserToUpdate(foundUser User, inputUser UpdateUserRequest) User {
	if inputUser.Email != "" {
		foundUser.Email = inputUser.Email
	}
	if inputUser.Name != "" {
		foundUser.Name = inputUser.Name
	}
	if inputUser.Password != "" {
		foundUser.Password = inputUser.Password
	}
	return foundUser
}

func createUser(req CreateUserRequest) (User, error) {
	return User{
		ID:    uuid.New().String(),
		Name:  req.Name,
		Email: req.Email,
	}, nil
}
