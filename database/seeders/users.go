package seeders

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

type seededUser struct {
	name         string
	email        string
	isAdmin      bool
	isGamemaster bool
}

func users(ctx context.Context) error {
	password, err := hash.Make(ctx, "something.simple")
	if err != nil {
		return fmt.Errorf("hash seeded password: %w", err)
	}

	verifiedAt := date.Now(ctx)

	accounts := []seededUser{
		{name: "Administrator", email: "admin@example.com", isAdmin: true},
		{name: "Gamemaster", email: "gamemaster@example.com", isGamemaster: true},
	}

	for n := 1; n <= 3; n++ {
		accounts = append(accounts, seededUser{
			name:  fmt.Sprintf("Player %d", n),
			email: fmt.Sprintf("player%d@example.com", n),
		})
	}

	for _, account := range accounts {
		_, _, err := model.FirstOrCreate[models.User](ctx,
			db.Values{"email": account.email},
			db.Values{
				"name":              account.name,
				"password":          password,
				"email_verified_at": &verifiedAt,
				"is_admin":          account.isAdmin,
				"is_gamemaster":     account.isGamemaster,
			},
		)
		if err != nil {
			return fmt.Errorf("seed user %s: %w", account.email, err)
		}
	}

	return nil
}
