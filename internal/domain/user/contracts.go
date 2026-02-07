package user

import (
	"context"
	"time"
)

const (
	RoleAdmin  = "admin"
	RoleAuthor = "author"
)

type User struct {
	ID           int64     `ksql:"id"`
	Name         string    `ksql:"name"`
	Email        string    `ksql:"email"`
	PasswordHash string    `ksql:"password_hash"`
	Role         string    `ksql:"role"`
	CreatedAt    time.Time `ksql:"created_at,timeNowUTC/skipUpdates"`
}

type IRepository interface {
	FindByID(ctx context.Context, id int64) (*User, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	Create(ctx context.Context, user *User) error
}

type IService interface {
	Login(ctx context.Context, email, password string) (*User, error)
	Logout(ctx context.Context) error
	CurrentUser(ctx context.Context) (*User, error)
}

