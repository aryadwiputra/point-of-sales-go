package apitokens

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// SessionOrToken resolves the user from the session first (the browser
// flushes with their login) and falls back to the Bearer token guard (device
// tokens). Returns nil when neither holds a user.
func SessionOrToken(r *web.Request) (*models.User, error) {
	if id := auth.ID(r); id != "" {
		userID, err := strconv.ParseInt(id, 10, 64)
		if err == nil {
			user, err := model.Find[models.User](r, userID)
			if err == nil {
				return &user, nil
			}
		}
	}

	return User(r)
}
