package actions

import (
	"context"
	"strconv"

	"go.laravel.com/model"

	"app/models"
)

// GetSetting returns the tenant's setting value for key, or the fallback when
// unset.
func GetSetting(ctx context.Context, tenantID int64, key, fallback string) string {
	setting, err := model.Query[models.Setting]().
		WhereEq("tenant_id", tenantID).
		WhereEq("key", key).
		First(ctx)
	if err != nil || setting.ID == 0 {
		return fallback
	}

	return setting.Value
}

// GetSettingInt returns the tenant's integer setting, or the fallback when
// unset or unparsable.
func GetSettingInt(ctx context.Context, tenantID int64, key string, fallback int) int {
	value, err := strconv.Atoi(GetSetting(ctx, tenantID, key, strconv.Itoa(fallback)))
	if err != nil {
		return fallback
	}

	return value
}

// GetSettingBool returns the tenant's boolean setting ("1"/"true" or
// "0"/"false"), or the fallback when unset.
func GetSettingBool(ctx context.Context, tenantID int64, key string, fallback bool) bool {
	value := GetSetting(ctx, tenantID, key, "")
	switch value {
	case "1", "true":
		return true
	case "0", "false":
		return false
	}

	return fallback
}

// SetSetting upserts the tenant's setting for key.
func SetSetting(ctx context.Context, tenantID int64, key, value string) error {
	setting, err := model.Query[models.Setting]().
		WhereEq("tenant_id", tenantID).
		WhereEq("key", key).
		First(ctx)
	if err == nil && setting.ID != 0 {
		setting.Value = value

		return model.Save(ctx, &setting)
	}

	setting = models.Setting{TenantID: tenantID, Key: key, Value: value}

	return model.Create(ctx, &setting)
}
