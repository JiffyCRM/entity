package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	DatabaseURL    string
	MembershipAddr string
	LogAddr        string
	GRPCPort       int
	LogLevel       slog.Level
}

func Load() (*Config, error) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	port := 50054
	if p := os.Getenv("GRPC_PORT"); p != "" {
		v, err := strconv.Atoi(p)
		if err != nil {
			return nil, fmt.Errorf("invalid GRPC_PORT: %w", err)
		}
		port = v
	}

	membershipAddr := os.Getenv("MEMBERSHIP_ADDR")
	if membershipAddr == "" {
		membershipAddr = "localhost:50052"
	}

	logAddr := os.Getenv("LOG_ADDR")
	if logAddr == "" {
		logAddr = "localhost:50056"
	}

	level, err := parseLogLevel(os.Getenv("LOG_LEVEL"))
	if err != nil {
		return nil, err
	}

	return &Config{
		DatabaseURL:    dbURL,
		MembershipAddr: membershipAddr,
		LogAddr:        logAddr,
		GRPCPort:       port,
		LogLevel:       level,
	}, nil
}

func parseLogLevel(raw string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "info":
		return slog.LevelInfo, nil
	case "debug":
		return slog.LevelDebug, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("LOG_LEVEL must be one of debug, info, warn, error")
	}
}
