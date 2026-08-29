package domain

type User struct {
	ID       string
	Name     string
	Email    string
	Password string
}

type UserRepository interface {
	Save(user User)
	FindAll() []User
	FindByID(id string) (User, bool)
	UpdateByID(id string, user User) (User, bool)
	DeleteByID(id string) bool
}
