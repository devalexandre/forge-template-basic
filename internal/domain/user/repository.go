package user

import (
	"context"
	"errors"

	"github.com/devalexandre/forge-db/core"
	"github.com/devalexandre/forge-db/database"
	apperrors "forge-basic-template/internal/helpers/errors"

	"github.com/vingarcia/ksql"
)

type UserRepository struct {
	core.IRepository
}

func NewRepository(db database.IDatabase) IRepository {
	return &UserRepository{
		IRepository: core.NewRepository("users", db),
	}
}

func (r *UserRepository) FindByID(ctx context.Context, id int64) (*User, error) {
	var u User
	err := r.QueryOne(ctx, &u, "FROM users WHERE id = $1", id)
	if errors.Is(err, ksql.ErrRecordNotFound) {
		return nil, apperrors.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	var u User
	err := r.QueryOne(ctx, &u, "FROM users WHERE email = $1", email)
	if errors.Is(err, ksql.ErrRecordNotFound) {
		return nil, apperrors.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) Create(ctx context.Context, user *User) error {
	return r.Insert(ctx, user)
}
