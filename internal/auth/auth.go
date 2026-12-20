package auth

import (
	"log/slog"

	"github.com/alexedwards/argon2id"
)

func HashPassword(p string) (string, error) {
	hash, err := argon2id.CreateHash(p, argon2id.DefaultParams)
	if err != nil {
		slog.Error("Failed to hash password", "error", err)
		return "", err
	}
	return hash, nil
}

func CheckPassword(p, hash string) (bool, error) {
	match, err := argon2id.ComparePasswordAndHash(p, hash)
	if err != nil {
		slog.Error("Error comparing", "error", err)
		return match, err
	}
	return match, nil
}
