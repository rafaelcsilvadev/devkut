// Package repository declares the persistence contracts of the auth module.
package repository

import (
	"context"

	"github.com/google/uuid"

	"devkurt/back-end/src/modules/auth/model"
)

// UserRepository stores and loads users.
//
// Create returns apperr.ErrAlreadyExists when the email or the username
// (compared case-insensitively) is already taken. GetByEmail and GetByID
// return apperr.ErrUserNotFound when no user matches.
type UserRepository interface {
	Create(ctx context.Context, user model.User) error
	GetByEmail(ctx context.Context, email string) (model.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (model.User, error)
}
