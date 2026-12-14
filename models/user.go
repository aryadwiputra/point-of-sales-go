package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

// User belongs to one tenant. Role is checked through auth.Ability policies;
// tenant_id is resolved per request by the tenants package, not here.
type User struct {
	ID              int64      `json:"id"`
	TenantID        *int64     `json:"tenant_id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Role            string     `json:"role" db:",default"`
	Password        string     `json:"-"`
	APIToken        *string    `json:"-"`
	APITokenHash    *string    `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Tenant  *Tenant      `json:"tenant,omitzero" model:"belongs_to"`
	Outlets []UserOutlet `json:"outlets,omitzero" model:"belongs_to_many,table=user_outlets"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// Users finds users globally by email: one account signs into every tenant
// whose membership they hold, and tenants.Resolve resolves the active tenant.
type Users struct {
	auth.ModelUsers[User]
}

func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().Find(ctx, id)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (Users) FindForLogin(ctx context.Context, login string) (*User, error) {
	user, err := model.Query[User]().Where("email", "=", login).First(ctx)
	if err != nil {
		return nil, err
	}

	return &user, nil
}
