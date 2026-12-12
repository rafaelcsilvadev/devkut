// Package fakes holds in-memory test doubles for the auth module.
package fakes

import (
	"context"
	"strings"
	"sync"

	"github.com/google/uuid"

	"devkurt/back-end/src/modules/auth/model"
	"devkurt/back-end/src/modules/auth/repository"
	"devkurt/back-end/src/shared/apperr"
)

var _ repository.UserRepository = (*UserRepository)(nil)

// UserRepository is an in-memory repository that enforces the same unique
// rules as the users table: unique email and case-insensitive unique username.
type UserRepository struct {
	mu    sync.Mutex
	users []model.User
}

func NewUserRepository() *UserRepository { return &UserRepository{} }

func (r *UserRepository) Create(_ context.Context, user model.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range r.users {
		if u.Email == user.Email || strings.EqualFold(u.Username, user.Username) {
			return apperr.ErrAlreadyExists
		}
	}
	r.users = append(r.users, user)
	return nil
}

func (r *UserRepository) GetByEmail(_ context.Context, email string) (model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range r.users {
		if u.Email == email {
			return u, nil
		}
	}
	return model.User{}, apperr.ErrUserNotFound
}

func (r *UserRepository) GetByID(_ context.Context, id uuid.UUID) (model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range r.users {
		if u.ID == id {
			return u, nil
		}
	}
	return model.User{}, apperr.ErrUserNotFound
}
