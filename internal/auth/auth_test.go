package auth

import (
	"net/http"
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

func TestGetBearerToken(t *testing.T) {
	headers := http.Header{}
	authorizationHeader := "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiYWRtaW4iOnRydWUsImlhdCI6MTUxNjIzOTAyMn0.KMUFsIDTnFmyG3nMiGM6H9FNFUROf3wh7SmqJp-QV30"
	tk := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiYWRtaW4iOnRydWUsImlhdCI6MTUxNjIzOTAyMn0.KMUFsIDTnFmyG3nMiGM6H9FNFUROf3wh7SmqJp-QV30"
	headers.Set("Authorization", authorizationHeader)

	token, err := GetBearerToken(headers)

	require.NoError(t, err)
	require.Equal(t, token, tk)
}

func TestGetBearerTokenMissingHeader(t *testing.T) {
	_, err := GetBearerToken(http.Header{})
	assert.Error(t, err)
}

func TestGetBearerTokenWrongScheme(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "Basic abc123")

	_, err := GetBearerToken(headers)
	assert.Error(t, err)
}

func TestRefreshTokenGeneration(t *testing.T) {
	token := MakeRefreshToken()
	assert.NotEqual(t, token, "")
}
