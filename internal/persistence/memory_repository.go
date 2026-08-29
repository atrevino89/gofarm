package persistence

import "github.com/atrevino89/gofarm/internal/domain"

type MemoryRepository struct {
	users []domain.User
}

func (r *MemoryRepository) Save(user domain.User) {
	r.users = append(r.users, user)
}

func (r *MemoryRepository) FindAll() []domain.User {
	return r.users
}

func (r *MemoryRepository) FindByID(id string) (domain.User, bool) {
	for _, v := range r.users {
		if v.ID == id {
			return v, true
		}
	}
	return domain.User{}, false
}

func (r *MemoryRepository) UpdateByID(id string, user domain.User) (domain.User, bool) {
	for k, v := range r.users {
		if v.ID == id {
			r.users[k] = user
			return user, true
		}
	}
	return domain.User{}, false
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
