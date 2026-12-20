package hasher

import (
	"errors"
	"fmt"

	"github.com/MahmudovMZ/sso-auth/pkg/models"
	"golang.org/x/crypto/bcrypt"
)

// BcryptHasher implements PasswordHasher with bcrypt.
type BcryptHasher struct{}

// Hash hashes the password with bcrypt.DefaultCost.
func (b BcryptHasher) Hash(pass string) ([]byte, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return hash, nil
}

// Compare checks the password against a bcrypt hash.
// Only a password mismatch becomes models.ErrInvalidCredentials;
// other bcrypt errors (for example, a corrupted hash) are wrapped and returned as is.
func (b BcryptHasher) Compare(pass string, hash []byte) error {
	err := bcrypt.CompareHashAndPassword(hash, []byte(pass))
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return models.ErrInvalidCredentials
		}
		return fmt.Errorf("error comparing password: %w", err)
	}
	return nil
}
