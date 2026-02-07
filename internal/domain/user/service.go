package user

import (
	"context"

	apperrors "forge-basic-template/internal/helpers/errors"

	"github.com/alexedwards/scs/v2"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo    IRepository
	session *scs.SessionManager
}

func NewService(repo IRepository, session *scs.SessionManager) IService {
	return &Service{repo: repo, session: session}
}

func (s *Service) Login(ctx context.Context, email, password string) (*User, error) {
	u, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		return nil, apperrors.ErrUnauthorized
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return nil, apperrors.ErrUnauthorized
	}

	s.session.RenewToken(ctx)
	s.session.Put(ctx, "user_id", u.ID)
	s.session.Put(ctx, "user_role", u.Role)

	return u, nil
}

func (s *Service) Logout(ctx context.Context) error {
	return s.session.Destroy(ctx)
}

func (s *Service) CurrentUser(ctx context.Context) (*User, error) {
	userID := s.session.GetInt64(ctx, "user_id")
	if userID == 0 {
		return nil, apperrors.ErrUnauthorized
	}
	return s.repo.FindByID(ctx, userID)
}
