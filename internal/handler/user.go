package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/atrevino89/gofarm/internal/domain"
	"github.com/google/uuid"
)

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

type UserHandler struct {
	repository domain.UserRepository
}

func writeRepositoryError(err error, w http.ResponseWriter) {
	if errors.Is(err, domain.ErrUserNotFound) {
		http.Error(w, "No user found by given ID", http.StatusNotFound)
		return
	}
	http.Error(w, "Something wrong happened", http.StatusInternalServerError)
}

func NewUserHandler(repository domain.UserRepository) *UserHandler {
	return &UserHandler{
		repository: repository,
	}
}

func (h *UserHandler) Users(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		_, succeed := extractIDFromURL(r)
		if succeed {
			h.GetUserByID(w, r)
			return
		}
		h.GetUsers(w, r)

	case http.MethodPost:
		h.CreateUser(w, r)

	case http.MethodPut:
		h.UpdateUser(w, r)

	case http.MethodDelete:
		h.DeleteUser(w, r)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	usersResponse := []UserResponse{}

	users, err := h.repository.FindAll()
	if err != nil {
		fmt.Errorf("findAll err: %w", err)
	}

	for _, v := range users {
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

func extractIDFromURL(r *http.Request) (string, bool) {
	url := strings.Split(r.URL.Path, "/")
	if len(url) == 3 && url[2] != "" {
		return url[2], true
	}
	return "", false
}

func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	id, succeed := extractIDFromURL(r)
	if !succeed {
		http.Error(w, "No ID in the url given", http.StatusBadRequest)
		return
	}

	user, err := h.repository.FindByID(id)
	if err != nil {
		writeRepositoryError(err, w)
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

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, ok := extractIDFromURL(r)
	if !ok {
		http.Error(w, "No good url given", http.StatusBadRequest)
		return
	}
	err := h.repository.DeleteByID(id)
	if err != nil {
		writeRepositoryError(err, w)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := extractIDFromURL(r)
	if !ok {
		http.Error(w, "No good url given", http.StatusBadRequest)
		return
	}
	var input UpdateUserRequest

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	foundUser, err := h.repository.FindByID(id)
	if err != nil {
		writeRepositoryError(err, w)
		return
	}

	user := buildUserToUpdate(foundUser, input)

	updatedUser, err := h.repository.UpdateByID(id, user)
	if err != nil {
		writeRepositoryError(err, w)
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

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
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

	err = h.repository.Save(user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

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

func buildUserToUpdate(foundUser domain.User, inputUser UpdateUserRequest) domain.User {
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

func createUser(req CreateUserRequest) (domain.User, error) {
	return domain.User{
		ID:       uuid.New().String(),
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}, nil
}
