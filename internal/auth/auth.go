package auth

import (
	"github.com/alexedwards/argon2id"
)

func HashPassword(p string) (string, error) {
	hash, err := argon2id.CreateHash(p, argon2id.DefaultParams)
	return hash, err
}

func CheckPassword(p, hash string) (bool, error) {
	match, err := argon2id.ComparePasswordAndHash(p, hash)
	return match, err
}
