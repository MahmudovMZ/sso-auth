package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/MahmudovMZ/sso-auth/internal/hasher"
	"github.com/MahmudovMZ/sso-auth/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- test doubles -----------------------------------------------------------

// stubHasher returns whatever error the test configures in Compare
// (nil means "password matches").
type stubHasher struct {
	compareErr error
}

func (h *stubHasher) Hash(password string) ([]byte, error) {
	return []byte("hash"), nil
}

func (h *stubHasher) Compare(password string, hash []byte) error {
	return h.compareErr
}

// countingTokenManager remembers how many tokens were issued.
type countingTokenManager struct {
	calls int
}

func (m *countingTokenManager) NewToken(user models.User, duration time.Duration) (string, error) {
	m.calls++
	return "token", nil
}

// singleUserStorage always returns the same stored user.
type singleUserStorage struct {
	user models.User
}

func (s *singleUserStorage) SaveUser(ctx context.Context, user *models.User) error {
	return nil
}

func (s *singleUserStorage) UserByEmail(ctx context.Context, email string) (*models.User, error) {
	u := s.user
	return &u, nil
}

// --- step 2: wrong password -------------------------------------------------

// Login must report a wrong password with models.ErrInvalidCredentials
// and must not issue a token. A real failure (for example, a corrupted hash)
// must NOT be reported as "invalid credentials", because that would hide a bug.
func TestLogin_PasswordCheckResults(t *testing.T) {
	errCorruptedHash := errors.New("corrupted hash")

	tests := []struct {
		name           string
		hasher         *stubHasher
		wantInvalid    bool  // expect models.ErrInvalidCredentials
		wantWrappedErr error // expect this original error to be kept (via %w)
	}{
		{
			name:        "hasher says password does not match",
			hasher:      &stubHasher{compareErr: models.ErrInvalidCredentials},
			wantInvalid: true,
		},
		{
			name:           "hasher fails with a real error",
			hasher:         &stubHasher{compareErr: errCorruptedHash},
			wantInvalid:    false,
			wantWrappedErr: errCorruptedHash,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			storage := &singleUserStorage{user: models.User{Email: "test@email.com", PasswordHash: []byte("hash")}}
			tokens := &countingTokenManager{}
			s := NewAuthService(storage, tt.hasher, tokens)

			// Act
			token, err := s.Login(context.Background(), "test@email.com", "wrong-password")

			// Assert
			require.Error(t, err)
			assert.Empty(t, token)
			assert.Zero(t, tokens.calls, "no token must be issued when login fails")

			if tt.wantInvalid {
				assert.ErrorIs(t, err, models.ErrInvalidCredentials)
			} else {
				assert.NotErrorIs(t, err, models.ErrInvalidCredentials)
			}
			if tt.wantWrappedErr != nil {
				assert.ErrorIs(t, err, tt.wantWrappedErr)
			}
		})
	}
}

// The same scenario with the real bcrypt hasher instead of a stub.
// This is the bug from the plan: today a wrong password surfaces as a raw bcrypt error.
func TestLogin_RealBcrypt(t *testing.T) {
	// Arrange
	bcryptHasher := hasher.BcryptHasher{}
	hash, err := bcryptHasher.Hash("correct-password")
	require.NoError(t, err)

	storage := &singleUserStorage{user: models.User{Email: "test@email.com", PasswordHash: hash}}

	t.Run("wrong password returns ErrInvalidCredentials", func(t *testing.T) {
		tokens := &countingTokenManager{}
		s := NewAuthService(storage, bcryptHasher, tokens)

		token, err := s.Login(context.Background(), "test@email.com", "wrong-password")

		require.Error(t, err)
		assert.ErrorIs(t, err, models.ErrInvalidCredentials)
		assert.Empty(t, token)
		assert.Zero(t, tokens.calls)
	})

	t.Run("correct password returns a token", func(t *testing.T) {
		tokens := &countingTokenManager{}
		s := NewAuthService(storage, bcryptHasher, tokens)

		token, err := s.Login(context.Background(), "test@email.com", "correct-password")

		require.NoError(t, err)
		assert.Equal(t, "token", token)
		assert.Equal(t, 1, tokens.calls)
	})
}
