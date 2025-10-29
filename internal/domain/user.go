package domain

import (
	"errors"
	"time"
)

type User struct {
	ID           string
	Login        string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func NewUser(id, login, passwordHash string) *User {
	return &User{
		ID:           id,
		Login:        login,
		PasswordHash: passwordHash,
	}
}

func (u *User) Validate() error {
	if u.Login == "" {
		return errors.New("login cannot be empty")
	}
	if u.PasswordHash == "" {
		return errors.New("password hash cannot be empty")
	}
	return nil
}
