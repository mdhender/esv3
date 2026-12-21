package impersonations

import (
	"fmt"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	target, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	if actions.IsImpersonating(r) {
		return web.Fail(auth.Deny("End your current impersonation before impersonating another account."))
	}

	if err := auth.Authorize(r, models.ImpersonateUser(&target)); err != nil {
		return web.Fail(err)
	}

	if err := actions.StartImpersonation(r, &target); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", fmt.Sprintf("Now impersonating %s.", target.Name))

	return web.RedirectRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if !actions.IsImpersonating(r) {
		return web.Abort(http.StatusForbidden)
	}

	if err := actions.StopImpersonation(r); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Ended impersonation.")

	return web.RedirectRoute("dashboard")
}
