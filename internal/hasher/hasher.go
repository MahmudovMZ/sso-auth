// Package hasher hashes and checks user passwords.
package hasher

// PasswordHasher hashes passwords and compares them with stored hashes.
type PasswordHasher interface {
	// Hash returns a hash of the password that is safe to store.
	Hash(password string) ([]byte, error)
	// Compare returns nil if the password matches the hash,
	// models.ErrInvalidCredentials if it does not match,
	// and any other error if the check itself failed (for example, a corrupted hash).
	Compare(password string, hash []byte) error
}
