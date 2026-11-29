package domain

import "errors"

var ErrUserNotFound = errors.New("user not found")

type User struct {
	ID       string
	Name     string
	Email    string
	Password string
}

type UserRepository interface {
	Save(user User) error
	FindAll() ([]User, error)
	FindByID(id string) (User, error)
	UpdateByID(id string, user User) (User, error)
	DeleteByID(id string) error
}
