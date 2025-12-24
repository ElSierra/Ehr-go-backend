package auth

import (
	"backend/internal/permission"
	"errors"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type password struct {
	plainText *string
	hash      string
}


type User struct {
	ID           uuid.UUID   `json:"id"`
	Email        string   `json:"email"`
	Role         permission.Role     `json:"role"`
	PasswordHash password `json:"-"`
}

func (password *password) Set(plainTextPassword string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(plainTextPassword), bcrypt.DefaultCost)

	if err != nil {
		return err
	}

	password.hash = string(hash)
	password.plainText = &plainTextPassword
	return nil

}

func (password *password) Matches(plainTextPassword string) (bool, error) {
	err := bcrypt.CompareHashAndPassword([]byte(password.hash), []byte(plainTextPassword))

	if err != nil {
		switch {
		case errors.Is(err, bcrypt.ErrMismatchedHashAndPassword):
			return false, nil
		default:
			return false, err
		}
	}
	return true, nil
}

func (u *User) GetHashedPassword() string {
	return u.PasswordHash.hash
}

func (u *User) SetHashedPassword(passwordHash string) {
	u.PasswordHash.hash = passwordHash
}
