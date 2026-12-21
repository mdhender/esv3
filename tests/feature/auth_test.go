package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestLoginPageRendersForGuests(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
}

func TestGuestsAreRedirectedFromDashboardToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestAuthenticatedUsersAreRedirectedAwayFromLogin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/login").AssertRedirect("/dashboard")
}

func TestUsersCanLogInAndLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)

	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard")

	client.Post("/logout", nil).
		AssertRedirect("/").
		AssertGuest()
}

func TestUsersCanLogInWithRememberMe(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
		"remember": {"true"},
	}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user).
		AssertCookiePresent("remember_web")
}

func TestLoginRejectsInvalidCredentials(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"wrong-password"},
	}).
		AssertRedirectBackWithErrors("email").
		AssertGuest()
}

func TestLoginValidatesRequiredFields(t *testing.T) {
	client := tests.New(t)

	client.From("/login").Post("/login", url.Values{
		"email":    {""},
		"password": {""},
	}).
		AssertRedirectBackWithErrors("email", "password").
		AssertGuest()
}
