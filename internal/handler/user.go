package handler

import (
	"errors"
	"net/http"

	"github.com/atrevino89/gofarm/internal/domain"
	"github.com/gin-gonic/gin"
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
	Email    string `json:"email" binding:"required"`
	Name     string `json:"name" binding:"required"`
	Password string `json:"password" binding:"required"`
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

func (h *UserHandler) GetUsers(c *gin.Context) {
	usersResponse := []UserResponse{}

	users, err := h.repository.FindAll()
	if err != nil {
		c.JSON(204, err)
	}

	for _, v := range users {
		resp := UserResponse{
			ID:    v.ID,
			Name:  v.Name,
			Email: v.Email,
		}
		usersResponse = append(usersResponse, resp)
	}

	c.JSON(200, usersResponse)
}

func (h *UserHandler) GetUserByID(c *gin.Context) {
	id := c.Param("id")
	user, err := h.repository.FindByID(id)
	if err != nil {
		c.JSON(204, err.Error())
	}

	resp := UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}

	c.JSON(http.StatusFound, resp)
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	id := c.Param("id")

	err := h.repository.DeleteByID(id)
	if err != nil {
		c.JSON(204, err.Error())
		return
	}

	c.Status(http.StatusFound)
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	id := c.Param("id")

	var input UpdateUserRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(204, err.Error())
	}
	foundUser, err := h.repository.FindByID(id)
	if err != nil {
		c.JSON(204, err.Error())
	}

	user := buildUserToUpdate(foundUser, input)

	updatedUser, err := h.repository.UpdateByID(id, user)
	if err != nil {
		c.JSON(204, err.Error())
	}

	resp := UserResponse{
		ID:    updatedUser.ID,
		Name:  updatedUser.Name,
		Email: updatedUser.Email,
	}

	c.JSON(http.StatusOK, resp)
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var input CreateUserRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := createUser(input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
	}
	err = h.repository.Save(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
	}

	resp := UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}

	c.JSON(200, resp)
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
