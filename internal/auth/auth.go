package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"
	"uuid"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
)

func HashPassword(p string) (string, error) {
	hash, err := argon2id.CreateHash(p, argon2id.DefaultParams)
	return hash, err
}

func CheckPassword(p, hash string) (bool, error) {
	match, err := argon2id.ComparePasswordAndHash(p, hash)
	return match, err
}

type CustomClaims struct {
	Name string `json:"name"`
	jwt.RegisteredClaims
}

func MakeJWT(userId uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	claims := CustomClaims{
		Name:      "Custom Name Test",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiresIn)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		Issuer:    "chirpy-access",
		Subject:   userId.String(),
		ID:        userId.String(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(tokenSecret))
	return signed, err
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (any, error) {
		return []byte(tokenSecret), nil
	})
	if err != nil {
		return uuid.UUID{}, err
	}

	id, err := token.Claims.GetSubject()
	if err != nil {
		return uuid.UUID{}, err
	}

	uid, err := uuid.Parse(id)
	if err != nil {
		return uuid.UUID{}, err
	}

	return uid, err
}

func GetBearerToken(headers http.Header) (string, error) {
	h := headers.Get("Authorization")
	if h == "" {
		return "", errors.New("authorization header not found")
	}

	token, ok := strings.CutPrefix(h, "Bearer ")
	if !ok {
		return "", errors.New("authorization header must start with 'Bearer '")
	}

	token = strings.TrimSpace(token)
	if token == "" {
		return "", errors.New("bearer token is empty")
	}

	return token, nil
}

func MakeRefreshToken() string {
	var token [32]byte
	_, _ = rand.Read(token[:])
	return hex.EncodeToString(token[:])
}

func GetAPIKey(headers http.Header) (string, error) {
	key := headers.Get("Authorization")
	if strings.TrimSpace(key) == "" {
		return "", errors.New("authorization key not found")
	}

	token, ok := strings.CutPrefix(key, "ApiKey ")
	if !ok {
		return "", errors.New("Invalid Bearer format")
	}

	return token, nil
}
