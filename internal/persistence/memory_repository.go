package persistence

import "github.com/atrevino89/gofarm/internal/domain"

type MemoryRepository struct {
	users []domain.User
}

func (r *MemoryRepository) Save(user domain.User) error {
	r.users = append(r.users, user)
	return nil
}

func (r *MemoryRepository) FindAll() ([]domain.User, error) {
	return r.users, nil
}

func (r *MemoryRepository) FindByID(id string) (domain.User, error) {
	for _, v := range r.users {
		if v.ID == id {
			return v, nil
		}
	}
	return domain.User{}, domain.ErrUserNotFound
}

func (r *MemoryRepository) UpdateByID(id string, user domain.User) (domain.User, error) {
	for k, v := range r.users {
		if v.ID == id {
			r.users[k] = user
			return user, nil
		}
	}
	return domain.User{}, domain.ErrUserNotFound
}

func (r *MemoryRepository) DeleteByID(id string) error {
	for k, v := range r.users {
		if v.ID == id {
			r.users = append(r.users[:k], r.users[k+1:]...)
			return nil
		}
	}
	return domain.ErrUserNotFound
}
