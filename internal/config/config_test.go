package config

import (
	"log/slog"
	"os"
	"testing"
)

func TestLoadMissingDatabaseURL(t *testing.T) {
	os.Unsetenv("DATABASE_URL")
	_, err := Load()
	if err == nil {
		t.Fatal("expected error when DATABASE_URL is missing")
	}
}

func TestLoadDefaults(t *testing.T) {
	os.Setenv("DATABASE_URL", "postgres://entity:entity@localhost:5436/entity?sslmode=delete")
	os.Unsetenv("GRPC_PORT")
	os.Unsetenv("MEMBERSHIP_ADDR")
	os.Unsetenv("LOG_ADDR")
	os.Unsetenv("LOG_LEVEL")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.LogAddr != "localhost:50056" {
		t.Fatalf("log addr = %s, want localhost:50056", cfg.LogAddr)
	}
	if cfg.DatabaseURL != "postgres://entity:entity@localhost:5436/entity?sslmode=delete" {
		t.Fatalf("database url = %s", cfg.DatabaseURL)
	}
	if cfg.GRPCPort != 50054 {
		t.Fatalf("port = %d, want 50054", cfg.GRPCPort)
	}
	if cfg.MembershipAddr != "localhost:50052" {
		t.Fatalf("membership addr = %s", cfg.MembershipAddr)
	}
	if cfg.LogLevel != slog.LevelInfo {
		t.Fatalf("log level = %s", cfg.LogLevel)
	}
}

func TestLoadCustomValues(t *testing.T) {
	os.Setenv("DATABASE_URL", "postgres://entity:entity@localhost:5436/entity?sslmode=disable")
	os.Setenv("GRPC_PORT", "50055")
	os.Setenv("MEMBERSHIP_ADDR", "membership:50052")
	os.Setenv("LOG_ADDR", "log:50056")
	os.Setenv("LOG_LEVEL", "debug")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.LogAddr != "log:50056" {
		t.Fatalf("log addr = %s, want log:50056", cfg.LogAddr)
	}
	if cfg.GRPCPort != 50055 {
		t.Fatalf("port = %d, want 50055", cfg.GRPCPort)
	}
	if cfg.MembershipAddr != "membership:50052" {
		t.Fatalf("membership addr = %s", cfg.MembershipAddr)
	}
	if cfg.LogLevel != slog.LevelDebug {
		t.Fatalf("log level = %s", cfg.LogLevel)
	}
}

func TestParseLogLevel(t *testing.T) {
	cases := map[string]slog.Level{
		"":        slog.LevelInfo,
		"info":    slog.LevelInfo,
		"debug":   slog.LevelDebug,
		"warn":    slog.LevelWarn,
		"warning": slog.LevelWarn,
		"error":   slog.LevelError,
	}
	for raw, want := range cases {
		got, err := parseLogLevel(raw)
		if err != nil {
			t.Errorf("parseLogLevel(%q) error = %v", raw, err)
			continue
		}
		if got != want {
			t.Errorf("parseLogLevel(%q) = %s, want %s", raw, got, want)
		}
	}

	if _, err := parseLogLevel("invalid"); err == nil {
		t.Error("expected error for invalid log level")
	}
}
