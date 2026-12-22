package auth_test

import (
	"context"
	"reflect"
	"strings"
	"testing"

	auth "github.com/MahmudovMZ/sso-auth"
	"github.com/MahmudovMZ/sso-auth/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These tests describe the PUBLIC API from a user's point of view (package auth_test).
// Most checks happen at compile time: if this file compiles, users can write the same code.

// --- compile-time checks ----------------------------------------------------

// A user's storage can be declared as auth.UserProvider without importing internal packages.
var _ auth.UserProvider = (*memoryStorage)(nil)

// A user can keep the service in a struct field, the most common real-world need.
type userHandler struct {
	auth *auth.Service
}

// A user can accept the service as a function parameter.
func useService(svc *auth.Service) *userHandler {
	return &userHandler{auth: svc}
}

// Code written for v0.4.0 hid the service behind its own interface (see README).
// *auth.Service must still satisfy it, so that code keeps compiling without changes.
type v04Authenticator interface {
	Register(ctx context.Context, email, password string) error
	Login(ctx context.Context, email, password string) (string, error)
}

var _ v04Authenticator = (*auth.Service)(nil)

// --- runtime checks ---------------------------------------------------------

// New must return the public wrapper type, not a type from an internal package.
func TestNew_ReturnsPublicServiceType(t *testing.T) {
	newType := reflect.TypeOf(auth.New)
	require.Equal(t, 2, newType.NumOut(), "New returns (service, error)")

	result := newType.Out(0)
	require.Equal(t, reflect.Pointer, result.Kind(), "New returns a pointer")

	pkgPath := result.Elem().PkgPath()
	assert.Equal(t, "github.com/MahmudovMZ/sso-auth", pkgPath, "the returned type must live in package auth")
	assert.False(t, strings.Contains(pkgPath, "/internal/"), "users cannot import internal packages")
	assert.Equal(t, "Service", result.Elem().Name())
}

// The wrapper must not expose more than the agreed API.
// If you add a new public method on purpose, add it to this list too.
func TestService_ExposesOnlyAgreedMethods(t *testing.T) {
	want := []string{"Login", "Register"}

	svcType := reflect.TypeOf((*auth.Service)(nil))
	var got []string
	for i := 0; i < svcType.NumMethod(); i++ {
		got = append(got, svcType.Method(i).Name)
	}

	assert.Equal(t, want, got)
}

// A variable typed as auth.UserProvider can be passed straight to New.
func TestNew_AcceptsPublicUserProvider(t *testing.T) {
	var storage auth.UserProvider = newMemoryStorage()

	svc, err := auth.New(storage, testSecret)

	require.NoError(t, err)
	require.NotNil(t, svc)
}

// The wrapper must forward calls without changing behavior:
// same results and the same library errors as before.
func TestService_ForwardsToInternalService(t *testing.T) {
	ctx := context.Background()
	svc, err := auth.New(newMemoryStorage(), testSecret)
	require.NoError(t, err)
	h := useService(svc)

	require.NoError(t, h.auth.Register(ctx, "alice@example.com", "correct-password"))

	token, err := h.auth.Login(ctx, "alice@example.com", "correct-password")
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	_, err = h.auth.Login(ctx, "alice@example.com", "wrong-password")
	assert.ErrorIs(t, err, models.ErrInvalidCredentials, "errors must pass through the wrapper unchanged")

	err = h.auth.Register(ctx, "", "password")
	assert.ErrorIs(t, err, models.ErrEmptyEmail)
}

// An empty secret is still rejected, and no half-built service is returned.
func TestNew_EmptySecret(t *testing.T) {
	svc, err := auth.New(newMemoryStorage(), "")

	assert.Error(t, err)
	assert.Nil(t, svc)
}
