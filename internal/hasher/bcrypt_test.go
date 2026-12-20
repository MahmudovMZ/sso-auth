package hasher

import (
	"testing"

	"github.com/MahmudovMZ/sso-auth/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBcryptHasher_Hash(t *testing.T) {
	h := BcryptHasher{}

	hash, err := h.Hash("my-password")

	require.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.NotEqual(t, []byte("my-password"), hash, "the password must never be stored as is")
}

func TestBcryptHasher_Compare(t *testing.T) {
	h := BcryptHasher{}
	validHash, err := h.Hash("correct-password")
	require.NoError(t, err)

	tests := []struct {
		name        string
		password    string
		hash        []byte
		wantErr     bool
		wantInvalid bool // expect models.ErrInvalidCredentials
	}{
		{
			name:     "correct password",
			password: "correct-password",
			hash:     validHash,
			wantErr:  false,
		},
		{
			name:        "wrong password",
			password:    "wrong-password",
			hash:        validHash,
			wantErr:     true,
			wantInvalid: true,
		},
		{
			// A broken hash in the database is a bug or data corruption,
			// not a wrong password. It must not be hidden behind ErrInvalidCredentials.
			name:        "corrupted hash (too short)",
			password:    "correct-password",
			hash:        validHash[:10],
			wantErr:     true,
			wantInvalid: false,
		},
		{
			name:        "not a bcrypt hash at all",
			password:    "correct-password",
			hash:        []byte("this is definitely not a bcrypt hash, but it is long enough"),
			wantErr:     true,
			wantInvalid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := h.Compare(tt.password, tt.hash)

			if !tt.wantErr {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			if tt.wantInvalid {
				assert.ErrorIs(t, err, models.ErrInvalidCredentials)
			} else {
				assert.NotErrorIs(t, err, models.ErrInvalidCredentials)
			}
		})
	}
}
