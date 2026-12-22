package commands

import (
	"context"
	"errors"
	"flag"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

// CreateUser creates a user account, optionally as an administrator or gamemaster.
type CreateUser struct {
	admin      bool
	gamemaster bool
}

type newUser struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *newUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().IgnoreCase()),
		rule.Field(&f.Password, rule.Required, rule.Password, hash.Password),
	)
}

func (*CreateUser) Name() string        { return "user:create" }
func (*CreateUser) Description() string { return "Create a user account" }

func (u *CreateUser) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&u.admin, "admin", false, "Make the user an administrator")
	flags.BoolVar(&u.gamemaster, "gamemaster", false, "Make the user a gamemaster")
}

func (u *CreateUser) Run(ctx context.Context, c *console.Console) error {
	if u.admin && u.gamemaster {
		return errors.New("choose either --admin or --gamemaster: administrators can't manage games")
	}

	input, err := askForUser(ctx, c)
	if err != nil {
		return err
	}

	failed, err := validation.Validate(ctx, &input)
	if err != nil {
		return err
	}
	if len(failed) > 0 {
		for _, messages := range failed.All() {
			for _, message := range messages {
				c.Error(message)
			}
		}

		return console.Exit(1)
	}

	password, err := hash.Make(ctx, input.Password)
	if err != nil {
		return err
	}

	user := models.User{
		Name:            input.Name,
		Email:           input.Email,
		EmailVerifiedAt: new(date.Now(ctx)),
		Password:        password,
		IsAdmin:         u.admin,
		IsGamemaster:    u.gamemaster,
	}
	if err := model.Create(ctx, &user); err != nil {
		return err
	}

	c.Successf("Created %s.", user.Email)

	return nil
}

func askForUser(ctx context.Context, c *console.Console) (newUser, error) {
	name, err := c.Ask(ctx, "Name", console.Required())
	if err != nil {
		return newUser{}, err
	}

	email, err := c.Ask(ctx, "Email address", console.Required())
	if err != nil {
		return newUser{}, err
	}

	password, err := c.Secret(ctx, "Password", console.Required())
	if err != nil {
		return newUser{}, err
	}

	confirmation, err := c.Secret(ctx, "Confirm password", console.Required())
	if err != nil {
		return newUser{}, err
	}
	if confirmation != password {
		c.Error("The passwords don't match.")

		return newUser{}, console.Exit(1)
	}

	return newUser{
		Name:     strings.TrimSpace(name),
		Email:    strings.ToLower(strings.TrimSpace(email)),
		Password: password,
	}, nil
}
