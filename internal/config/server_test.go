package config

import (
	"os"
	"testing"
)

func TestParseServerCli(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    serverConfigValues
		wantErr bool
	}{
		{name: "defaults", want: serverConfigValues{Address: "localhost:8080", StoreSeconds: 300, FileStoragePath: "metrics.json", Restore: true}},
		{name: "address flag", args: []string{"-a", "localhost:9090"}, want: serverConfigValues{Address: "localhost:9090", StoreSeconds: 300, FileStoragePath: "metrics.json", Restore: true}},
		{name: "address validation deferred", args: []string{"-a", "invalid"}, want: serverConfigValues{Address: "invalid", StoreSeconds: 300, FileStoragePath: "metrics.json", Restore: true}},
		{name: "unknown flag", args: []string{"-unknown"}, wantErr: true},
		{name: "missing value", args: []string{"-a"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseServerCli(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseServerCli() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Errorf("parseServerCli() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestParseServerEnv(t *testing.T) {
	base := serverConfigValues{Address: "localhost:9090"}
	tests := []struct {
		name    string
		environ map[string]string
		want    serverConfigValues
		wantErr bool
	}{
		{name: "nil environment", want: base},
		{name: "empty environment", environ: map[string]string{}, want: base},
		{name: "unrelated variable", environ: map[string]string{"OTHER": "value"}, want: base},
		{name: "address override", environ: map[string]string{"ADDRESS": "localhost:7070"}, want: serverConfigValues{Address: "localhost:7070"}},
		{name: "address validation deferred", environ: map[string]string{"ADDRESS": "invalid"}, want: serverConfigValues{Address: "invalid"}},
		{name: "port validation deferred", environ: map[string]string{"ADDRESS": "localhost:abc"}, want: serverConfigValues{Address: "localhost:abc"}},
		{name: "port range validation deferred", environ: map[string]string{"ADDRESS": "localhost:65536"}, want: serverConfigValues{Address: "localhost:65536"}},
	}
	// Explicit input must be independent of the process environment, even for nil.
	t.Setenv("ADDRESS", "invalid")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := base
			got, err := parseServerEnv(input, tt.environ)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseServerEnv() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Errorf("parseServerEnv() = %+v, want %+v", got, tt.want)
			}
			if input != base {
				t.Errorf("input changed: %+v, want %+v", input, base)
			}
		})
	}
}

func TestValidateServerConfig(t *testing.T) {
	tests := []struct {
		name    string
		address string
		wantErr bool
	}{
		{name: "valid", address: "localhost:8080"},
		{name: "IPv4", address: "127.0.0.1:8080"},
		{name: "IPv6", address: "[::1]:8080"},
		{name: "minimum port", address: "localhost:1"},
		{name: "maximum port", address: "localhost:65535"},
		{name: "empty address", wantErr: true},
		{name: "missing port", address: "localhost", wantErr: true},
		{name: "empty port", address: "localhost:", wantErr: true},
		{name: "invalid port", address: "localhost:abc", wantErr: true},
		{name: "zero port", address: "localhost:0", wantErr: true},
		{name: "negative port", address: "localhost:-1", wantErr: true},
		{name: "port out of range", address: "localhost:65536", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := validateServerConfig(serverConfigValues{Address: tt.address}); (err != nil) != tt.wantErr {
				t.Errorf("validateServerConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestParseServerConfig(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		environ map[string]string
		want    ServerConfig
		wantErr bool
	}{
		{name: "defaults", want: ServerConfig{Address: "localhost:8080", StoreSeconds: 300, FileStoragePath: "metrics.json", Restore: true}},
		{
			name: "storage flags", args: []string{"-f", "cli.json", "-r=false"},
			want: ServerConfig{Address: "localhost:8080", StoreSeconds: 300, FileStoragePath: "cli.json", Restore: false},
		},
		{
			name: "storage environment overrides flags", args: []string{"-f", "cli.json", "-r=true"},
			environ: map[string]string{"FILE_STORAGE_PATH": "env.json", "RESTORE": "false"},
			want:    ServerConfig{Address: "localhost:8080", StoreSeconds: 300, FileStoragePath: "env.json", Restore: false},
		},
		{name: "invalid restore value", environ: map[string]string{"RESTORE": "invalid"}, wantErr: true},
		{name: "flag", args: []string{"-a", "localhost:9090"}, want: ServerConfig{Address: "localhost:9090", StoreSeconds: 300, FileStoragePath: "metrics.json", Restore: true}},
		{name: "environment", environ: map[string]string{"ADDRESS": "localhost:7070"}, want: ServerConfig{Address: "localhost:7070", StoreSeconds: 300, FileStoragePath: "metrics.json", Restore: true}},
		{name: "environment overrides flag", args: []string{"-a", "localhost:9090"}, environ: map[string]string{"ADDRESS": "localhost:7070"}, want: ServerConfig{Address: "localhost:7070", StoreSeconds: 300, FileStoragePath: "metrics.json", Restore: true}},
		{name: "environment corrects invalid flag value", args: []string{"-a", "invalid"}, environ: map[string]string{"ADDRESS": "localhost:7070"}, want: ServerConfig{Address: "localhost:7070", StoreSeconds: 300, FileStoragePath: "metrics.json", Restore: true}},
		{name: "invalid env does not fall back to flag", args: []string{"-a", "localhost:9090"}, environ: map[string]string{"ADDRESS": "invalid"}, wantErr: true},
		{name: "unknown flag", args: []string{"-unknown"}, wantErr: true},
		{name: "missing flag value", args: []string{"-a"}, environ: map[string]string{"ADDRESS": "localhost:7070"}, wantErr: true},
		{name: "invalid final port", environ: map[string]string{"ADDRESS": "localhost:abc"}, wantErr: true},
		{name: "final port out of range", environ: map[string]string{"ADDRESS": "localhost:65536"}, wantErr: true},
		{name: "invalid final address", args: []string{"-a", "invalid"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, key := range []string{"ADDRESS", "STORE_INTERVAL", "FILE_STORAGE_PATH", "RESTORE"} {
				t.Setenv(key, "")
				if err := os.Unsetenv(key); err != nil {
					t.Fatal(err)
				}
			}
			for key, value := range tt.environ {
				t.Setenv(key, value)
			}
			got, err := ParseServerConfig(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseServerConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Errorf("ParseServerConfig() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
