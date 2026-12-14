package apitokens

import (
	"crypto/sha256"
	"encoding/hex"

	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/models"
)

// EnsureAPIToken issues and returns a plaintext API token for the user,
// storing its SHA-256 hash. Callers send the plaintext once; the hash is
// all the database keeps.
func EnsureAPIToken(r *web.Request, user *models.User) (string, error) {
	if user.APIToken != nil && *user.APIToken != "" {
		return *user.APIToken, nil
	}

	token := str.Random(40)
	sum := sha256.Sum256([]byte(token))
	hashed := hex.EncodeToString(sum[:])

	user.APIToken = &token
	user.APITokenHash = &hashed

	if err := model.Save(r, user); err != nil {
		return "", err
	}

	return token, nil
}
