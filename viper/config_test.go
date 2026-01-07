package config

import (
	"os"
	"testing"
)

func TestLoadConfig_TableDriven(t *testing.T) {
	tests := []struct {
		name      string
		env       map[string]string
		wantName  string
		wantPort  int
		wantDebug bool
	}{
		{
			name:      "read from file",
			env:       map[string]string{},
			wantName:  "test-app",
			wantPort:  9999,
			wantDebug: true,
		},
		{
			name: "env override",
			env: map[string]string{
				"APP_NAME": "env-app",
			},
			wantName:  "env-app",
			wantPort:  9999,
			wantDebug: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 清理环境
			for k := range tt.env {
				os.Unsetenv(k)
			}

			// 设置环境变量
			for k, v := range tt.env {
				os.Setenv(k, v)
				defer os.Unsetenv(k)
			}

			cfg, err := LoadConfig("test.env")
			if err != nil {
				t.Fatalf("LoadConfig failed: %v", err)
			}

			if cfg.AppName != tt.wantName {
				t.Errorf("AppName = %s, want %s", cfg.AppName, tt.wantName)
			}
			if cfg.AppPort != tt.wantPort {
				t.Errorf("AppPort = %d, want %d", cfg.AppPort, tt.wantPort)
			}
			if cfg.Debug != tt.wantDebug {
				t.Errorf("Debug = %v, want %v", cfg.Debug, tt.wantDebug)
			}
		})
	}
}
