package actions

import (
	"database/sql"
	"errors"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const impersonatorSessionKey = "impersonator_id"

func IsImpersonating(r *web.Request) bool {
	_, ok := ImpersonatorID(r)

	return ok
}

func ImpersonatorID(r *web.Request) (int64, bool) {
	if !r.HasSession() {
		return 0, false
	}

	return r.Session().Value[int64](impersonatorSessionKey)
}

func Impersonator(r *web.Request) (*models.User, error) {
	id, ok := ImpersonatorID(r)
	if !ok {
		return nil, nil
	}

	user, err := model.Find[models.User](r, id)
	if errors.Is(err, sql.ErrNoRows) {
		r.Session().Forget(impersonatorSessionKey)

		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load impersonator %d: %w", id, err)
	}

	return &user, nil
}

func StartImpersonation(r *web.Request, target *models.User) error {
	admin := models.CurrentUser(r)
	r.Session().Put(impersonatorSessionKey, admin.ID)

	if err := auth.Login(r, target, false); err != nil {
		r.Session().Forget(impersonatorSessionKey)

		return fmt.Errorf("impersonate user %d: %w", target.ID, err)
	}

	inertia.ClearHistory(r)

	return nil
}

func StopImpersonation(r *web.Request) error {
	adminID, ok := r.Session().Pull[int64](impersonatorSessionKey)
	if !ok {
		return nil
	}

	admin, err := model.Find[models.User](r, adminID)
	if errors.Is(err, sql.ErrNoRows) {
		if logoutErr := auth.Logout(r); logoutErr != nil {
			return fmt.Errorf("logout after missing impersonator %d: %w", adminID, logoutErr)
		}
		inertia.ClearHistory(r)

		return nil
	}
	if err != nil {
		return fmt.Errorf("find impersonator %d: %w", adminID, err)
	}

	if err := auth.Login(r, &admin, false); err != nil {
		return fmt.Errorf("restore impersonator %d: %w", adminID, err)
	}

	inertia.ClearHistory(r)

	return nil
}
