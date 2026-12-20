// Package service contains the core authentication business logic.
package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/MahmudovMZ/sso-auth/internal/hasher"
	"github.com/MahmudovMZ/sso-auth/pkg/models"
	"github.com/google/uuid"
)

// UserProvider is the storage interface that must be implemented by the caller.
// It abstracts the database layer so the library works with any storage backend.
//
// Emails passed to both methods are already normalized
// (trimmed and lower-cased) by the library.
type UserProvider interface {
	// SaveUser persists a new user to the storage.
	// It must return models.ErrUserAlreadyExists (it may be wrapped)
	// if a user with the same email already exists.
	SaveUser(ctx context.Context, user *models.User) error
	// UserByEmail retrieves a user by their email address.
	// It must return either a non-nil user or a non-nil error, never (nil, nil).
	// If no user is found, it must return models.ErrUserNotFound (it may be wrapped).
	UserByEmail(ctx context.Context, email string) (*models.User, error)
}

// TokenManager is the interface for JWT token generation.
type TokenManager interface {
	// NewToken generates a signed JWT token for the given user and duration.
	NewToken(user models.User, duration time.Duration) (string, error)
}

// AuthService handles user registration and login logic.
type AuthService struct {
	storage      UserProvider
	hasher       hasher.PasswordHasher
	tokenManager TokenManager
}

// NewAuthService creates a new AuthService with the given dependencies.
func NewAuthService(storage UserProvider, hasher hasher.PasswordHasher, tokenManager TokenManager) *AuthService {
	return &AuthService{storage: storage, hasher: hasher, tokenManager: tokenManager}
}

// Register creates a new user with the given email and password.
//
// The email is normalized (trimmed and lower-cased) and validated, and the
// password is validated, before anything else happens. The password itself
// is never changed; it is hashed with bcrypt before being stored.
//
// Errors: models.ErrEmptyEmail, models.ErrWrongEmailFormat,
// models.ErrEmptyPassword, models.ErrPassIsTooLong for invalid input;
// models.ErrUserAlreadyExists (from the storage) if the email is taken.
func (s *AuthService) Register(ctx context.Context, email, password string) error {
	clearEmail, err := emailNormalizeAndCheck(email)
	if err != nil {
		return err
	}
	err = checkPassword(password)
	if err != nil {
		return err
	}
	pass, err := s.hasher.Hash(password)
	if err != nil {
		return err
	}

	user := models.User{
		ID:           uuid.New(),
		Email:        clearEmail,
		PasswordHash: pass,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.storage.SaveUser(ctx, &user); err != nil {
		return err
	}

	return nil
}

// Login authenticates a user and returns a signed JWT token on success.
// The token is valid for 24 hours.
//
// An unknown email and a wrong password both return models.ErrInvalidCredentials,
// so the caller cannot tell which emails are registered. Invalid input returns
// the same validation errors as Register. Any other error means that
// the storage or the password check failed.
func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	clearEmail, err := emailNormalizeAndCheck(email)
	if err != nil {
		return "", err
	}
	err = checkPassword(password)
	if err != nil {
		return "", err
	}
	user, err := s.storage.UserByEmail(ctx, clearEmail)
	if err != nil {
		if errors.Is(err, models.ErrUserNotFound) {
			return "", models.ErrInvalidCredentials
		}
		return "", fmt.Errorf("failed to get user by email: %w", err)
	}

	// A UserProvider that breaks its contract returns (nil, nil).
	// This is a storage bug, not a wrong password, so it is not ErrInvalidCredentials.
	if user == nil {
		return "", errors.New("storage returned nil")
	}

	err = s.hasher.Compare(password, user.PasswordHash)
	if err != nil {
		if errors.Is(err, models.ErrInvalidCredentials) {
			return "", err
		}
		return "", fmt.Errorf("failed to compare password: %w", err)
	}
	token, err := s.tokenManager.NewToken(*user, time.Hour*24)
	if err != nil {
		return "", err
	}

	return token, nil
}

// emailNormalizeAndCheck trims spaces and lower-cases the email first,
// and only then validates it. It returns the normalized email.
// Register and Login must both use it, so emails are stored and searched in the same form.
func emailNormalizeAndCheck(email string) (string, error) {
	trimmed := strings.TrimSpace(email)
	toLower := strings.ToLower(trimmed)

	if toLower == "" {
		return "", models.ErrEmptyEmail
	}
	if !strings.Contains(toLower, "@") {
		return "", models.ErrWrongEmailFormat
	}

	return toLower, nil
}

// checkPassword validates the password without changing it.
// The 72-byte limit comes from bcrypt; len counts bytes, not characters.
func checkPassword(pass string) error {
	if pass == "" {
		return models.ErrEmptyPassword
	}
	if len(pass) > 72 {
		return models.ErrPassIsTooLong
	}
	return nil
}
