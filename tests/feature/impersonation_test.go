package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminCanImpersonateAndEndImpersonation(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) {
		u.IsAdmin = true
	})
	player := client.Create(factories.User)

	client.Post("/login", url.Values{
		"email":    {admin.Email},
		"password": {"password"},
	}).AssertAuthenticatedAs(&admin)

	client.Post(fmt.Sprintf("/impersonations/%d", player.ID), nil).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&player)

	page := client.Get("/dashboard").AssertOK().AssertInertia("Dashboard")
	page.AssertProp("auth.user.id", player.ID)
	page.AssertProp("auth.impersonator.id", admin.ID)

	client.Delete("/impersonations").
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&admin)

	restored := client.Get("/dashboard").AssertOK().AssertInertia("Dashboard")
	restored.AssertProp("auth.user.id", admin.ID)
	restored.AssertProp("auth.impersonator", nil)
}

func TestLoggingOutWhileImpersonatingEndsImpersonationInsteadOfSigningOut(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) {
		u.IsAdmin = true
	})
	player := client.Create(factories.User)

	client.Post("/login", url.Values{
		"email":    {admin.Email},
		"password": {"password"},
	}).AssertAuthenticatedAs(&admin)

	client.Post(fmt.Sprintf("/impersonations/%d", player.ID), nil).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&player)

	// Logging out while impersonating ends the impersonation and restores the admin.
	client.Post("/logout", nil).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&admin)

	restored := client.Get("/dashboard").AssertOK().AssertInertia("Dashboard")
	restored.AssertProp("auth.user.id", admin.ID)
	restored.AssertProp("auth.impersonator", nil)

	// A subsequent logout signs out the administrator normally.
	client.Post("/logout", nil).
		AssertRedirect("/").
		AssertGuest()
}

func TestNonAdminCannotImpersonate(t *testing.T) {
	client := tests.New(t)
	gamemaster := client.Create(factories.User, func(u *models.User) {
		u.IsGamemaster = true
	})
	player := client.Create(factories.User)

	client.ActingAs(&gamemaster).
		Post(fmt.Sprintf("/impersonations/%d", player.ID), nil).
		AssertForbidden()
}

func TestAdminCannotImpersonateSelf(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) {
		u.IsAdmin = true
	})

	client.ActingAs(&admin).
		Post(fmt.Sprintf("/impersonations/%d", admin.ID), nil).
		AssertForbidden()
}

func TestAdminCannotStartNestedImpersonation(t *testing.T) {
	client := tests.New(t)
	adminA := client.Create(factories.User, func(u *models.User) {
		u.IsAdmin = true
	})
	adminB := client.Create(factories.User, func(u *models.User) {
		u.IsAdmin = true
	})
	player := client.Create(factories.User)

	client.Post("/login", url.Values{
		"email":    {adminA.Email},
		"password": {"password"},
	}).AssertAuthenticatedAs(&adminA)

	client.Post(fmt.Sprintf("/impersonations/%d", adminB.ID), nil).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&adminB)

	client.Post(fmt.Sprintf("/impersonations/%d", player.ID), nil).
		AssertForbidden()

	// Still impersonating adminB, and logging out returns to adminA.
	client.Post("/logout", nil).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&adminA)
}

func TestEndingImpersonationWhenNotImpersonatingIsForbidden(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) {
		u.IsAdmin = true
	})

	client.ActingAs(&admin).
		Delete("/impersonations").
		AssertForbidden()
}

func TestGuestsCannotImpersonate(t *testing.T) {
	client := tests.New(t)
	player := client.Create(factories.User)

	client.Post(fmt.Sprintf("/impersonations/%d", player.ID), nil).
		AssertRedirect("/login")

	client.Delete("/impersonations").
		AssertRedirect("/login")
}
