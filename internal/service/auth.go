package service

import (
	"context"
	"errors"

	"study-api/internal/models"
	"study-api/internal/repository"
	"study-api/pkg/token"

	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("invalid email or password")

type AuthService struct {
	Repo   *repository.UserRepository
	Tokens *token.Manager
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, *models.User, error) {
	user, err := s.Repo.FindByEmail(ctx, email)
	if errors.Is(err, repository.ErrNotFound) {
		return "", nil, errors.New("invalid email ")
	}
	if err != nil {
		return "", nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", nil, ErrInvalidCredentials
	}

	signed, err := s.Tokens.Generate(user.ID.Hex(), user.Email, user.Role)
	if err != nil {
		return "", nil, err
	}
	return signed, user, nil
}
