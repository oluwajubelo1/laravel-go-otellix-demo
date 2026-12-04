package models

import (
	"context"
	"errors"
	"strconv"
)

// User is someone who can sign in to the demo.
type User struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	Email         string  `json:"email"`
	Password      string  `json:"-"`
	RememberToken *string `json:"-"`
}

// Demo lists the demo's users. Anyone can sign in as any of them.
var Demo = []User{
	{ID: 1, Name: "Ada", Email: "ada@example.com"},
	{ID: 2, Name: "Grace", Email: "grace@example.com"},
	{ID: 3, Name: "Alan", Email: "alan@example.com"},
}

// DemoUsers finds the demo's users for Laravel's authentication, in place of
// a users table.
type DemoUsers struct{}

// Find returns the demo user with the ID, or nil if there's none.
func (DemoUsers) Find(ctx context.Context, id string) (*User, error) {
	for i := range Demo {
		if strconv.FormatInt(Demo[i].ID, 10) == id {
			user := Demo[i]
			return &user, nil
		}
	}

	return nil, nil
}

// FindForLogin returns the demo user with the email address, or nil if
// there's none.
func (DemoUsers) FindForLogin(ctx context.Context, email string) (*User, error) {
	for i := range Demo {
		if Demo[i].Email == email {
			user := Demo[i]
			return &user, nil
		}
	}

	return nil, nil
}

// UpdatePassword refuses, since demo users have no passwords.
func (DemoUsers) UpdatePassword(ctx context.Context, user *User, hash string) error {
	return errors.New("demo users have no passwords")
}

// UpdateRememberToken keeps the token on the user, since there's no table to
// keep it in. Laravel calls it when a user signs out.
func (DemoUsers) UpdateRememberToken(ctx context.Context, user *User, token string) error {
	user.RememberToken = &token

	return nil
}
