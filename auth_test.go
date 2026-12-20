package auth_test

import (
	"context"
	"strings"
	"sync"
	"testing"

	auth "github.com/MahmudovMZ/sso-auth"
	"github.com/MahmudovMZ/sso-auth/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Integration tests: the whole chain auth.New -> bcrypt -> storage -> JWT,
// used exactly the way a library user would use it (package auth_test = outside view).

// memoryStorage is a simple UserProvider that follows the error contract:
// it returns the library's own errors.
type memoryStorage struct {
	mu    sync.Mutex
	users map[string]models.User
}

func newMemoryStorage() *memoryStorage {
	return &memoryStorage{users: make(map[string]models.User)}
}

func (s *memoryStorage) SaveUser(_ context.Context, user *models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[user.Email]; ok {
		return models.ErrUserAlreadyExists
	}
	s.users[user.Email] = *user
	return nil
}

func (s *memoryStorage) UserByEmail(_ context.Context, email string) (*models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	user, ok := s.users[email]
	if !ok {
		return nil, models.ErrUserNotFound
	}
	return &user, nil
}

const testSecret = "test-secret-key-that-is-long-enough"

func TestIntegration_RegisterThenLogin(t *testing.T) {
	ctx := context.Background()
	svc, err := auth.New(newMemoryStorage(), testSecret)
	require.NoError(t, err)

	require.NoError(t, svc.Register(ctx, "alice@example.com", "correct-password"))

	t.Run("correct password returns a JWT", func(t *testing.T) {
		token, err := svc.Login(ctx, "alice@example.com", "correct-password")

		require.NoError(t, err)
		assert.Len(t, strings.Split(token, "."), 3, "a JWT has three dot-separated parts")
	})

	t.Run("wrong password returns ErrInvalidCredentials", func(t *testing.T) {
		token, err := svc.Login(ctx, "alice@example.com", "wrong-password")

		require.Error(t, err)
		assert.ErrorIs(t, err, models.ErrInvalidCredentials)
		assert.Empty(t, token)
	})
}

// An unknown email and a wrong password must be indistinguishable for the caller:
// same sentinel error and the same error text.
func TestIntegration_UnknownEmailLooksLikeWrongPassword(t *testing.T) {
	ctx := context.Background()
	svc, err := auth.New(newMemoryStorage(), testSecret)
	require.NoError(t, err)
	require.NoError(t, svc.Register(ctx, "alice@example.com", "correct-password"))

	_, errWrongPassword := svc.Login(ctx, "alice@example.com", "wrong-password")
	_, errUnknownEmail := svc.Login(ctx, "nobody@example.com", "any-password")

	require.Error(t, errWrongPassword)
	require.Error(t, errUnknownEmail)
	assert.ErrorIs(t, errUnknownEmail, models.ErrInvalidCredentials)
	assert.NotErrorIs(t, errUnknownEmail, models.ErrUserNotFound)
	assert.Equal(t, errWrongPassword.Error(), errUnknownEmail.Error(),
		"the error text must not reveal whether the email exists")
}

// Different spellings of the same email must be treated as one user.
func TestIntegration_EmailNormalization(t *testing.T) {
	ctx := context.Background()
	svc, err := auth.New(newMemoryStorage(), testSecret)
	require.NoError(t, err)

	require.NoError(t, svc.Register(ctx, "  Alice@Example.COM ", "correct-password"))

	t.Run("login with a different case works", func(t *testing.T) {
		token, err := svc.Login(ctx, "alice@example.com", "correct-password")

		require.NoError(t, err)
		assert.NotEmpty(t, token)
	})

	t.Run("registering the same email in another case is a duplicate", func(t *testing.T) {
		err := svc.Register(ctx, "ALICE@EXAMPLE.COM", "another-password")

		assert.ErrorIs(t, err, models.ErrUserAlreadyExists)
	})
}

// The password is NOT normalized: spaces and case inside it matter.
func TestIntegration_PasswordIsNotNormalized(t *testing.T) {
	ctx := context.Background()
	svc, err := auth.New(newMemoryStorage(), testSecret)
	require.NoError(t, err)

	require.NoError(t, svc.Register(ctx, "bob@example.com", "Secret Pass "))

	tests := []struct {
		name     string
		password string
	}{
		{"trailing space removed", "Secret Pass"},
		{"lower case", "secret pass "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Login(ctx, "bob@example.com", tt.password)

			assert.ErrorIs(t, err, models.ErrInvalidCredentials)
		})
	}
}

// Register must pass the storage error through so the caller can detect it.
func TestIntegration_RegisterTwice(t *testing.T) {
	ctx := context.Background()
	svc, err := auth.New(newMemoryStorage(), testSecret)
	require.NoError(t, err)

	require.NoError(t, svc.Register(ctx, "alice@example.com", "password-1"))
	err = svc.Register(ctx, "alice@example.com", "password-2")

	assert.ErrorIs(t, err, models.ErrUserAlreadyExists)
}
