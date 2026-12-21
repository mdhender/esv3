package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type User struct {
	model.Model

	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	IsAdmin         bool       `json:"is_admin"`
	IsGamemaster    bool       `json:"is_gamemaster"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	GameGamemasters []GameGamemaster `json:"game_gamemasters,omitzero" model:"has_many"`
	Players         []Player         `json:"players,omitzero" model:"has_many"`
	GameInvitations []GameInvitation `json:"game_invitations,omitzero" model:"has_many"`
}

var _ auth.Authenticatable = User{}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func ImpersonateUser(target *User) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if !user.IsAdmin {
			return auth.Deny("Only administrators may impersonate other accounts.")
		}
		if user.ID == target.ID {
			return auth.Deny("You cannot impersonate your own account.")
		}

		return nil
	}
}
