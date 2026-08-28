package handler

type UserRepository interface {
	Save(user User)
	FindAll() []User
	FindByID(id string) (User, bool)
	UpdateByID(id string, user User) (User, bool)
	DeleteByID(id string) bool
}

type MemoryRepository struct {
	users []User
}

func (r *MemoryRepository) Save(user User) {
	r.users = append(r.users, user)
}

func (r *MemoryRepository) FindAll() []User {
	return r.users
}

func (r *MemoryRepository) FindByID(id string) (User, bool) {
	for _, v := range r.users {
		if v.ID == id {
			return v, true
		}
	}
	return User{}, false
}

func (r *MemoryRepository) UpdateByID(id string, user User) (User, bool) {
	for k, v := range r.users {
		if v.ID == id {
			r.users[k] = user
			return user, true
		}
	}
	return User{}, false
}

func (r *MemoryRepository) DeleteByID(id string) bool {
	for k, v := range r.users {
		if v.ID == id {
			r.users = append(r.users[:k], r.users[k+1:]...)
			return true
		}
	}
	return false
}
