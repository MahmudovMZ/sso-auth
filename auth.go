// Package auth provides a lightweight SDK for user authentication.
// It handles password hashing and JWT token generation under the hood.
// The caller only needs to implement the UserProvider interface.
package auth

import (
	"context"
	"fmt"

	"github.com/MahmudovMZ/sso-auth/internal/hasher"
	"github.com/MahmudovMZ/sso-auth/internal/lib/jwt"
	"github.com/MahmudovMZ/sso-auth/internal/service"
)

// UserProvider is the storage interface that you implement to plug in your own database.
// It is an alias, so there is a single definition of the contract.
//
// Rules for implementations:
//   - Emails passed to both methods are already normalized (trimmed and lower-cased).
//   - SaveUser must return models.ErrUserAlreadyExists (it may be wrapped)
//     if a user with the same email already exists.
//   - UserByEmail must return models.ErrUserNotFound (it may be wrapped)
//     if no user has the given email.
//   - UserByEmail must return either a non-nil user or a non-nil error, never (nil, nil).
type UserProvider = service.UserProvider

// Service registers users and logs them in.
// Create it with New. It is safe to keep it in a struct field
// or pass it around as *Service.
type Service struct {
	svc *service.AuthService
}

// New creates a new authentication service.
// The secretKey is used to sign JWT tokens and must not be empty;
// on an empty secret New returns an error and a nil *Service.
//
// Example:
//
//	svc, err := auth.New(storage, os.Getenv("JWT_SECRET"))
//	if err != nil {
//	    log.Fatal(err)
//	}
func New(storage UserProvider, secretKey string) (*Service, error) {
	passHasher := hasher.BcryptHasher{}

	jwtManager, err := jwt.New(secretKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create jwt manager: %w", err)
	}

	inner := service.NewAuthService(storage, passHasher, jwtManager)

	return &Service{svc: inner}, nil
}

// Login authenticates a user and returns a signed JWT token that is valid for 24 hours.
//
// An unknown email and a wrong password both return models.ErrInvalidCredentials.
// Invalid input returns the same validation errors as Register.
// Any other error means that the storage or the password check failed.
func (s *Service) Login(ctx context.Context, email, password string) (string, error) {
	return s.svc.Login(ctx, email, password)
}

// Register creates a new user with the given email and password.
//
// The email is normalized (trimmed and lower-cased) and validated, the password
// is validated and hashed with bcrypt, and the user is saved through UserProvider.
//
// Errors: models.ErrEmptyEmail, models.ErrWrongEmailFormat, models.ErrEmptyPassword,
// models.ErrPassIsTooLong for invalid input; models.ErrUserAlreadyExists from the
// storage if the email is taken.
func (s *Service) Register(ctx context.Context, email, password string) error {
	return s.svc.Register(ctx, email, password)
}
