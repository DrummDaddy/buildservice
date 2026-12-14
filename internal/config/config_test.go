package config

import "testing"

func TestLoad(t *testing.T) {
	t.Setenv("APP_PORT", ":9999")
	t.Setenv("DB_PATH", "./test.db")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}
	if cfg.AppPort != ":9999" {
		t.Fatalf("Expected :9999, got %s", cfg.AppPort)
	}
	if cfg.DBPath != "./test.db" {
		t.Fatalf("Expected :./test.db, got %s", cfg.DBPath)
	}
}

func TestGetEnv(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue string
		envValue     string
		want         string
	}{
		{
			name:         "env variable is set",
			key:          "MY_VAR",
			defaultValue: "default",
			envValue:     "custom",
			want:         "custom",
		},
		{
			name:         "env variable is empty",
			key:          "EMPTY_VAR",
			defaultValue: "default",
			envValue:     "",
			want:         "default",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(tt.key, tt.envValue)

			got := getEnv(tt.key, tt.defaultValue)
			if got != tt.want {
				t.Errorf("getEnv() = %v, want %v", got, tt.want)
			}

		})
	}
}
