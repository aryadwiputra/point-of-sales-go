package apitokens

import (
	"crypto/sha256"
	"encoding/hex"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// User resolves the API user from the Authorization: Bearer header by
// matching the SHA-256 hash of the token against users.api_token. Returns
// nil when the request carries no valid token.
func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	sum := sha256.Sum256([]byte(token))
	user, err := model.Query[models.User]().
		Where("api_token_hash", "=", hex.EncodeToString(sum[:])).
		First(r)
	if err != nil {
		return nil, err
	}

	return &user, nil
}
