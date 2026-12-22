package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
)

func newUserAnswers(email, password, confirmation string) []laraveltest.CommandOption {
	return []laraveltest.CommandOption{
		laraveltest.Answer("Name", "Avery"),
		laraveltest.Answer("Email address", email),
		laraveltest.Answer("Password", password),
		laraveltest.Answer("Confirm password", confirmation),
	}
}

func TestCreateUserCommandAssignsTheRequestedRole(t *testing.T) {
	for command, want := range map[string]struct{ admin, gamemaster bool }{
		"user:create":              {},
		"user:create --admin":      {admin: true},
		"user:create --gamemaster": {gamemaster: true},
	} {
		t.Run(command, func(t *testing.T) {
			client := tests.New(t)

			client.Command(command, newUserAnswers("Avery@Example.com", "correct-horse", "correct-horse")...).
				AssertSuccessful().
				AssertErrorOutputContains("Created avery@example.com.")

			client.AssertDatabaseHas("users", db.Values{
				"name":          "Avery",
				"email":         "avery@example.com",
				"is_admin":      want.admin,
				"is_gamemaster": want.gamemaster,
			})
			client.Post("/login", url.Values{
				"email":    {"avery@example.com"},
				"password": {"correct-horse"},
			}).AssertRedirect("/dashboard")
		})
	}
}

func TestCreateUserCommandRejectsInvalidAnswers(t *testing.T) {
	for name, answers := range map[string][]laraveltest.CommandOption{
		"invalid email":        newUserAnswers("avery", "correct-horse", "correct-horse"),
		"short password":       newUserAnswers("avery@example.com", "short", "short"),
		"mismatched passwords": newUserAnswers("avery@example.com", "correct-horse", "wrong-horse"),
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)

			client.Command("user:create --admin", answers...).AssertExitCode(1)

			client.AssertDatabaseCount("users", 0)
		})
	}
}

func TestCreateUserCommandRejectsAnEmailInUse(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Command("user:create --admin", newUserAnswers(user.Email, "correct-horse", "correct-horse")...).
		AssertExitCode(1)

	client.AssertDatabaseCount("users", 1)
}

func TestCreateUserCommandRejectsBothRoles(t *testing.T) {
	client := tests.New(t)

	client.Command("user:create --admin --gamemaster").AssertFailed()

	client.AssertDatabaseCount("users", 0)
}
