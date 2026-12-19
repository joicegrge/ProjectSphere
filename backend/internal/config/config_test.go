package config

import "testing"

// TestLoad checks the defaults and that each wrong setting is rejected.
func TestLoad(t *testing.T) {
	const validURL = "postgres://user:pass@localhost:5432/db"
	const validSecret = "a-test-secret-with-32-characters"

	tests := []struct {
		name    string
		env     map[string]string
		wantErr bool
	}{
		{"defaults are applied", map[string]string{"JWT_SECRET": validSecret, "DATABASE_URL": validURL}, false},
		{"database url is required", map[string]string{"JWT_SECRET": validSecret}, true},
		{"secret is required", map[string]string{"DATABASE_URL": validURL}, true},
		{"secret is too short", map[string]string{"DATABASE_URL": validURL, "JWT_SECRET": "short"}, true},
		{"unknown environment", map[string]string{"JWT_SECRET": validSecret, "DATABASE_URL": validURL, "APP_ENV": "staging"}, true},
		{"port is not a number", map[string]string{"JWT_SECRET": validSecret, "DATABASE_URL": validURL, "PORT": "abc"}, true},
		{"port out of range", map[string]string{"JWT_SECRET": validSecret, "DATABASE_URL": validURL, "PORT": "70000"}, true},
		{"unknown log level", map[string]string{"JWT_SECRET": validSecret, "DATABASE_URL": validURL, "LOG_LEVEL": "loud"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear every variable first so the developer's machine cannot affect the test.
			for _, key := range []string{"APP_ENV", "PORT", "LOG_LEVEL", "DATABASE_URL", "JWT_SECRET", "TRUSTED_PROXIES"} {
				t.Setenv(key, tt.env[key])
			}

			cfg, err := Load()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Load() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && (cfg.Port != "8080" || cfg.AppEnv != EnvDevelopment) {
				t.Errorf("unexpected defaults: %+v", cfg)
			}
		})
	}
}
