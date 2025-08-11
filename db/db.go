package db

import (
	"context"
	"database/sql"

	"github.com/goropikari/go_db_parallel_test/model"
)

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

type UserRepository struct {
	db *sql.DB
}

func (r *UserRepository) Get(ctx context.Context, id int64) (*model.User, error) {
	query := "SELECT id, name, email FROM users WHERE id = ?"
	row := r.db.QueryRowContext(ctx, query, id)

	var user model.User
	err := row.Scan(&user.ID, &user.Name, &user.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No user found
		}
		return nil, err // Other error
	}
	return &user, nil
}

func (r *UserRepository) Save(ctx context.Context, user *model.User) (int64, error) {
	query := "INSERT INTO users (name, email) VALUES (?, ?)"
	result, err := r.db.ExecContext(ctx, query, user.Name, user.Email)
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *UserRepository) Update(ctx context.Context, name, email string) error {
	query := "UPDATE users SET name = ? WHERE email = ?"
	_, err := r.db.ExecContext(ctx, query, name, email)
	return err
}
