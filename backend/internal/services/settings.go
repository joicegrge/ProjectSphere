package services

import (
	"context"
	"fmt"
	"strings"

	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/repositories"
)

// SettingsService reads and changes the platform settings.
type SettingsService struct{ store *repositories.Store }

// NewSettingsService creates the service.
func NewSettingsService(store *repositories.Store) *SettingsService {
	return &SettingsService{store: store}
}

// Get returns the current settings.
func (s *SettingsService) Get(ctx context.Context) (domain.Settings, error) {
	values, err := s.store.Settings.All(ctx)
	if err != nil {
		return domain.Settings{}, fmt.Errorf("load settings: %w", err)
	}
	return domain.SettingsFrom(values), nil
}

// Update saves all settings and records what was changed.
func (s *SettingsService) Update(ctx context.Context, actor Actor, settings domain.Settings) (domain.Settings, error) {
	settings.SupportEmail = strings.ToLower(strings.TrimSpace(settings.SupportEmail))

	err := s.store.InTx(ctx, func(tx *repositories.Store) error {
		stored, err := tx.Settings.All(ctx)
		if err != nil {
			return err
		}
		before := domain.SettingsFrom(stored).Values()

		changes := map[string]any{}
		for key, value := range settings.Values() {
			if err := tx.Settings.Set(ctx, key, value, actor.UserID); err != nil {
				return err
			}
			if before[key] != value {
				changes[key] = map[string]string{"from": before[key], "to": value}
			}
		}
		if len(changes) == 0 {
			return nil
		}
		return tx.Audit.Record(ctx, repositories.AuditEntry{
			ActorID: &actor.UserID, Action: "settings.updated", EntityType: "platform_setting",
			Details: changes, IPAddress: actor.IPAddress,
		})
	})
	if err != nil {
		return domain.Settings{}, fmt.Errorf("update settings: %w", err)
	}
	return settings, nil
}
