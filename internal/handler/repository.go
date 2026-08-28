package handler

type UserRepository struct {
	users []User
}

func (r *UserRepository) Save(user User) {
	r.users = append(r.users, user)
}

func (r *UserRepository) FindAll() []User {
	return r.users
}

func (r *UserRepository) FindByID(id string) (User, bool) {
	for _, v := range r.users {
		if v.ID == id {
			return v, true
		}
	}
	return User{}, false
}

func (r *UserRepository) UpdateByID(id string, user User) (User, bool) {
	for k, v := range r.users {
		if v.ID == id {
			r.users[k] = user
			return user, true
		}
	}
	return User{}, false
}

func (r *UserRepository) DeleteByID(id string) bool {
	for k, v := range r.users {
		if v.ID == id {
			r.users = append(r.users[:k], r.users[k+1:]...)
			return true
		}
	}
	return false
}
