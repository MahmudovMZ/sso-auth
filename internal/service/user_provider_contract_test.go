package service

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/MahmudovMZ/sso-auth/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- test doubles -----------------------------------------------------------

// lookupStorage returns exactly what the test configures from UserByEmail.
type lookupStorage struct {
	user *models.User
	err  error
}

func (s *lookupStorage) SaveUser(ctx context.Context, user *models.User) error {
	return nil
}

func (s *lookupStorage) UserByEmail(ctx context.Context, email string) (*models.User, error) {
	return s.user, s.err
}

// spyHasher records whether Compare was called. Compare always says "match".
type spyHasher struct {
	compareCalled bool
}

func (h *spyHasher) Hash(password string) ([]byte, error) {
	return []byte("hash"), nil
}

func (h *spyHasher) Compare(password string, hash []byte) error {
	h.compareCalled = true
	return nil
}

// --- step 3: UserProvider contract in Login ---------------------------------

// "User not found" must look exactly like "wrong password" from the outside,
// so nobody can find out which emails are registered (user enumeration).
func TestLogin_UserNotFound_ReturnsInvalidCredentials(t *testing.T) {
	tests := []struct {
		name       string
		storageErr error
	}{
		{"storage returns ErrUserNotFound", models.ErrUserNotFound},
		{"storage wraps ErrUserNotFound with context", fmt.Errorf("postgres: select user: %w", models.ErrUserNotFound)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			storage := &lookupStorage{user: nil, err: tt.storageErr}
			tokens := &countingTokenManager{}
			s := NewAuthService(storage, &spyHasher{}, tokens)

			// Act
			token, err := s.Login(context.Background(), "nobody@email.com", "any-password")

			// Assert
			require.Error(t, err)
			assert.ErrorIs(t, err, models.ErrInvalidCredentials)
			assert.NotErrorIs(t, err, models.ErrUserNotFound, "the caller must not be able to tell 'no such user' from 'wrong password'")
			assert.Empty(t, token)
			assert.Zero(t, tokens.calls)
		})
	}
}

// A real storage failure (database down, timeout, ...) is NOT "invalid credentials".
// Hiding it would make outages look like users typing wrong passwords.
func TestLogin_StorageFailure_IsNotInvalidCredentials(t *testing.T) {
	// Arrange
	errDBDown := errors.New("connection refused")
	storage := &lookupStorage{user: nil, err: errDBDown}
	tokens := &countingTokenManager{}
	s := NewAuthService(storage, &spyHasher{}, tokens)

	// Act
	token, err := s.Login(context.Background(), "test@email.com", "any-password")

	// Assert
	require.Error(t, err)
	assert.ErrorIs(t, err, errDBDown, "the original storage error must be kept (wrap it with %w)")
	assert.NotErrorIs(t, err, models.ErrInvalidCredentials)
	assert.Empty(t, token)
	assert.Zero(t, tokens.calls)
}

// A broken UserProvider may return (nil, nil). Login must not panic on that;
// it must return an error and no token. Which error is up to you.
func TestLogin_StorageReturnsNilNil_DoesNotPanic(t *testing.T) {
	// Arrange
	storage := &lookupStorage{user: nil, err: nil}
	hasher := &spyHasher{}
	tokens := &countingTokenManager{}
	s := NewAuthService(storage, hasher, tokens)

	// Act
	var (
		token string
		err   error
	)
	require.NotPanics(t, func() {
		token, err = s.Login(context.Background(), "test@email.com", "any-password")
	})

	// Assert
	require.Error(t, err)
	assert.Empty(t, token)
	assert.False(t, hasher.compareCalled, "there is no user, so there is nothing to compare")
	assert.Zero(t, tokens.calls)
}

// Register must pass ErrUserAlreadyExists from the storage through,
// so the caller can answer "409 Conflict".
func TestRegister_UserAlreadyExists_IsDetectable(t *testing.T) {
	// Arrange
	storage := &saveErrStorage{err: fmt.Errorf("postgres: insert user: %w", models.ErrUserAlreadyExists)}
	s := NewAuthService(storage, &spyHasher{}, &countingTokenManager{})

	// Act
	err := s.Register(context.Background(), "taken@email.com", "password123")

	// Assert
	assert.ErrorIs(t, err, models.ErrUserAlreadyExists)
}

type saveErrStorage struct {
	err error
}

func (s *saveErrStorage) SaveUser(ctx context.Context, user *models.User) error {
	return s.err
}

func (s *saveErrStorage) UserByEmail(ctx context.Context, email string) (*models.User, error) {
	return nil, models.ErrUserNotFound
}
