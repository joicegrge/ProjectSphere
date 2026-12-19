package domain

import "strconv"

// Keys of the rows in platform_settings.
const (
	SettingSupportEmail = "support_email"
	SettingMaxUploadMB  = "max_upload_mb"
	SettingSessionHours = "session_hours"
)

// Settings are the platform-wide options that the Super Admin can change.
type Settings struct {
	SupportEmail string // shown on the login page
	MaxUploadMB  int    // largest file upload
	SessionHours int    // length of a login without "Remember me"
}

// SettingsFrom builds the settings from database rows. A missing or damaged value
// falls back to a safe default, so a new installation works without any rows.
func SettingsFrom(values map[string]string) Settings {
	return Settings{
		SupportEmail: values[SettingSupportEmail],
		MaxUploadMB:  numberOr(values[SettingMaxUploadMB], 10),
		SessionHours: numberOr(values[SettingSessionHours], 8),
	}
}

// Values is the opposite of SettingsFrom.
func (s Settings) Values() map[string]string {
	return map[string]string{
		SettingSupportEmail: s.SupportEmail,
		SettingMaxUploadMB:  strconv.Itoa(s.MaxUploadMB),
		SettingSessionHours: strconv.Itoa(s.SessionHours),
	}
}

func numberOr(text string, fallback int) int {
	if number, err := strconv.Atoi(text); err == nil && number > 0 {
		return number
	}
	return fallback
}
