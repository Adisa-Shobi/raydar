package config_test

import (
	"testing"

	"github.com/shobi/raydar-backend/internal/core/config"
)

func TestValidateProductionConfig(t *testing.T) {
	cases := []struct {
		name        string
		environment string
		token       string
		wantErr     bool
	}{
		{"production without token", config.EnvProduction, "", true},
		{"production with token", config.EnvProduction, "secret", false},
		{"staging without token", config.EnvStaging, "", false},
		{"development without token", config.EnvDevelopment, "", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &config.Config{}
			cfg.Server.Environment = tc.environment
			cfg.Server.CFOriginToken = tc.token

			err := config.ValidateProductionConfig(cfg)
			if (err != nil) != tc.wantErr {
				t.Errorf("wantErr=%v, got err=%v", tc.wantErr, err)
			}
		})
	}
}
