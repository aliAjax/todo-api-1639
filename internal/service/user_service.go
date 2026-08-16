package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"todo-api/internal/model"
	"todo-api/internal/repository"
)

type UserService struct {
	users *repository.UserRepository
}

func NewUserService(users *repository.UserRepository) *UserService {
	return &UserService{users: users}
}

func (s *UserService) CreateUser(ctx context.Context, name, email string) (model.User, error) {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)
	if name == "" {
		return model.User{}, newValidationError("name is required")
	}
	if utf8.RuneCountInString(name) > 100 {
		return model.User{}, newValidationError("name must not exceed 100 characters")
	}
	if email == "" {
		return model.User{}, newValidationError("email is required")
	}
	if utf8.RuneCountInString(email) > 200 {
		return model.User{}, newValidationError("email must not exceed 200 characters")
	}
	if parsed, err := mail.ParseAddress(email); err != nil || parsed.Address != email {
		return model.User{}, newValidationError("email is invalid")
	}

	exists, err := s.users.ExistsByEmail(ctx, email)
	if err != nil {
		return model.User{}, err
	}
	if exists {
		return model.User{}, ErrEmailAlreadyExists
	}

	now := time.Now().UTC().Format(time.RFC3339)
	user := model.User{
		Name:      name,
		Email:     email,
		CreatedAt: now,
		UpdatedAt: now,
	}
	return s.users.Create(ctx, user)
}

func (s *UserService) GetUser(ctx context.Context, id int64) (model.User, error) {
	user, err := s.users.GetByID(ctx, id)
	return user, mapUserRepositoryError(err)
}

func (s *UserService) ListUsers(ctx context.Context) ([]model.User, error) {
	return s.users.List(ctx)
}

func (s *UserService) Exists(ctx context.Context, id int64) (bool, error) {
	return s.users.Exists(ctx, id)
}

func mapUserRepositoryError(err error) error {
	if errors.Is(err, repository.ErrUserNotFound) {
		return ErrUserNotFound
	}
	return err
}
