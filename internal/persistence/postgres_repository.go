package persistence

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/atrevino89/gofarm/internal/domain"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Save(user domain.User) error {
	_, err := r.db.Exec(
		"INSERT INTO users (id, name, email, password) VALUES ($1, $2, $3, $4)",
		user.ID,
		user.Name,
		user.Email,
		user.Password,
	)
	if err != nil {
		return fmt.Errorf("sql open err %w", err)
	}
	return nil
}

func (r *PostgresRepository) FindAll() ([]domain.User, error) {
	rows, err := r.db.Query("SELECT id, name, email FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var user domain.User

		err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)

	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (r *PostgresRepository) FindByID(id string) (domain.User, error) {
	row := r.db.QueryRow(
		"SELECT id, name, email, password FROM users WHERE id = $1",
		id,
	)
	var user domain.User
	err := row.Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Password,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrUserNotFound
	}

	if err != nil {
		return domain.User{}, fmt.Errorf("scan err %w", err)
	}

	return user, nil
}

func (r *PostgresRepository) UpdateByID(id string, user domain.User) (domain.User, error) {
	return domain.User{}, nil
}

func (r *PostgresRepository) DeleteByID(id string) error {
	return nil
}

// CREATE TABLE users (
// 	id TEXT PRIMARY KEY,
// 	name TEXT NOT NULL,
// 	email TEXT NOT NULL,
// 	password TEXT NOT NULL
// );
