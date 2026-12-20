package service

import (
	"context"
	"strings"
	"testing"

	"github.com/MahmudovMZ/sso-auth/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- test doubles -----------------------------------------------------------

// recordingStorage remembers which emails reached the storage layer.
type recordingStorage struct {
	savedEmails  []string
	lookedUpWith []string
}

func (s *recordingStorage) SaveUser(ctx context.Context, user *models.User) error {
	s.savedEmails = append(s.savedEmails, user.Email)
	return nil
}

func (s *recordingStorage) UserByEmail(ctx context.Context, email string) (*models.User, error) {
	s.lookedUpWith = append(s.lookedUpWith, email)
	return &models.User{Email: email, PasswordHash: []byte("hash")}, nil
}

// --- step 4: input validation in Register -----------------------------------

func TestRegister_InvalidInput(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		password string
		wantErr  error
	}{
		{"empty email", "", "password123", models.ErrEmptyEmail},
		{"email of only spaces (normalize first, then validate)", "   ", "password123", models.ErrEmptyEmail},
		{"email without @", "alice.example.com", "password123", models.ErrWrongEmailFormat},
		{"empty password", "alice@example.com", "", models.ErrEmptyPassword},
		{"password of 73 bytes", "alice@example.com", strings.Repeat("a", 73), models.ErrPassIsTooLong},
		// The limit is in BYTES, not characters: "я" takes 2 bytes in UTF-8,
		// so 37 such letters are 74 bytes although len([]rune(...)) is only 37.
		{"password of 37 cyrillic letters = 74 bytes", "alice@example.com", strings.Repeat("я", 37), models.ErrPassIsTooLong},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			storage := &recordingStorage{}
			s := NewAuthService(storage, &spyHasher{}, &countingTokenManager{})

			// Act
			err := s.Register(context.Background(), tt.email, tt.password)

			// Assert
			assert.ErrorIs(t, err, tt.wantErr)
			assert.Empty(t, storage.savedEmails, "invalid input must never reach the storage")
		})
	}
}

// Boundary values must still be accepted.
func TestRegister_ValidBoundaryInput(t *testing.T) {
	tests := []struct {
		name     string
		password string
	}{
		{"password of exactly 72 bytes", strings.Repeat("a", 72)},
		{"password of 1 byte", "a"},
		// Spaces inside a password are meaningful and must be kept as is.
		{"password with spaces around it", "  secret  "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			storage := &recordingStorage{}
			s := NewAuthService(storage, &spyHasher{}, &countingTokenManager{})

			err := s.Register(context.Background(), "alice@example.com", tt.password)

			require.NoError(t, err)
			assert.Len(t, storage.savedEmails, 1)
		})
	}
}

// --- step 4: email normalization --------------------------------------------

func TestRegister_NormalizesEmail(t *testing.T) {
	// Arrange
	storage := &recordingStorage{}
	s := NewAuthService(storage, &spyHasher{}, &countingTokenManager{})

	// Act
	err := s.Register(context.Background(), "  Alice@Example.COM ", "password123")

	// Assert
	require.NoError(t, err)
	require.Len(t, storage.savedEmails, 1)
	assert.Equal(t, "alice@example.com", storage.savedEmails[0], "storage must receive the normalized email")
}

func TestLogin_NormalizesEmail(t *testing.T) {
	// Arrange
	storage := &recordingStorage{}
	s := NewAuthService(storage, &spyHasher{}, &countingTokenManager{})

	// Act
	_, err := s.Login(context.Background(), " ALICE@example.com\t", "password123")

	// Assert
	require.NoError(t, err)
	require.Len(t, storage.lookedUpWith, 1)
	assert.Equal(t, "alice@example.com", storage.lookedUpWith[0], "storage must be queried with the normalized email")
}

// Login with obviously invalid input must fail fast: no storage call, no token.
// Which error to return is up to you (a validation error or ErrInvalidCredentials).
func TestLogin_EmptyInput_FailsWithoutStorageCall(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		password string
	}{
		{"empty email", "", "password123"},
		{"email of only spaces", "   ", "password123"},
		{"empty password", "alice@example.com", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			storage := &recordingStorage{}
			tokens := &countingTokenManager{}
			s := NewAuthService(storage, &spyHasher{}, tokens)

			token, err := s.Login(context.Background(), tt.email, tt.password)

			require.Error(t, err)
			assert.Empty(t, token)
			assert.Empty(t, storage.lookedUpWith, "no need to query the storage for obviously invalid input")
			assert.Zero(t, tokens.calls)
		})
	}
}
