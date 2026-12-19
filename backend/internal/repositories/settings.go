package repositories

import (
	"context"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/ent/platformsetting"
)

// SettingRepository reads and writes the platform settings.
type SettingRepository struct{ client *ent.Client }

// All returns every stored setting by its key.
func (r *SettingRepository) All(ctx context.Context) (map[string]string, error) {
	rows, err := r.client.PlatformSetting.Query().All(ctx)
	if err != nil {
		return nil, err
	}
	values := make(map[string]string, len(rows))
	for _, row := range rows {
		values[row.Key] = row.Value
	}
	return values, nil
}

// Set updates a setting, or creates it the first time.
func (r *SettingRepository) Set(ctx context.Context, key, value string, userID uuid.UUID) error {
	updated, err := r.client.PlatformSetting.Update().
		Where(platformsetting.Key(key)).
		SetValue(value).SetUpdatedByID(userID).
		Save(ctx)
	if err != nil || updated > 0 {
		return err
	}
	return r.client.PlatformSetting.Create().
		SetKey(key).SetValue(value).SetUpdatedByID(userID).
		Exec(ctx)
}
