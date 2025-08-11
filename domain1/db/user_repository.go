package db

import (
	"context"
	"database/sql"

	rootdb "github.com/goropikari/go_db_parallel_test/db"
	"github.com/goropikari/go_db_parallel_test/model"
)

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{UserRepository: rootdb.NewUserRepository(db)}
}

type UserRepository struct {
	*rootdb.UserRepository
}

func (r *UserRepository) Get(ctx context.Context, id int64) (*model.User, error) {
	return r.UserRepository.Get(ctx, id)
}

func (r *UserRepository) Save(ctx context.Context, user *model.User) (int64, error) {
	return r.UserRepository.Save(ctx, user)
}

func (r *UserRepository) Update(ctx context.Context, name, email string) error {
	return r.UserRepository.Update(ctx, name, email)
}
