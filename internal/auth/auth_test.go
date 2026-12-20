package auth

import (
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var secret = "test-secret"

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("Pranish123")
	require.NoError(t, err)
	require.NotEqual(t, "Pranish123", hash)

	ok, err := CheckPassword("Pranish123", hash)
	require.NoError(t, err)
	assert.True(t, ok)

	ok, err = CheckPassword("wrong", hash)
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestJWT_RoundTrip(t *testing.T) {
	id := uuid.New()
	token, err := MakeJWT(id, secret, time.Hour)
	require.NoError(t, err)

	got, err := ValidateJWT(token, secret)
	require.NoError(t, err)
	assert.Equal(t, id, got)
}

func TestJWTExpired(t *testing.T) {
	token, err := MakeJWT(uuid.New(), secret, -time.Minute)
	require.NoError(t, err)

	_, err = ValidateJWT(token, secret)
	assert.Error(t, err)
}

func TestJWTWrongSecret(t *testing.T) {
	token, err := MakeJWT(uuid.New(), secret, time.Hour)
	require.NoError(t, err)

	_, err = ValidateJWT(token, "other-secret")
	assert.Error(t, err)
}
