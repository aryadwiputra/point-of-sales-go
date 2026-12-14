package sessions

import (
	"fmt"
	"time"

	"go.laravel.com/hash"
	"go.laravel.com/web"

	"app/models"
)

// StepUp protects a route with a recent-password-confirmation window (15
// minutes, like Dikasir's EnsureRecentPasswordConfirmation): the user must
// POST /confirm-password before the route works. The window is tracked in
// the session.
func StepUp(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return next(r)
	}

	if confirmed, ok := r.Session().Value[int64]("password_confirmed_at"); ok &&
		time.Since(time.Unix(confirmed, 0)) <= 15*time.Minute {
		return next(r)
	}

	r.Session().Flash("step_up_required", true)

	return web.Redirect("/confirm-password")
}

// ConfirmPassword re-authenticates the user with their password and opens
// the step-up window.
func ConfirmPassword(r *web.Request) *web.Response {
	form, err := r.Validate[struct {
		Password string `json:"password"`
	}]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(401)
	}

	if !hash.Check(form.Password, user.Password) {
		return web.Fail(fmt.Errorf("password salah"))
	}

	r.Session().Put("password_confirmed_at", time.Now().Unix())

	return web.Redirect("/dashboard")
}
