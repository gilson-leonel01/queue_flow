package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	ServiceName     string
	HTTPAddr        string
	PostgresDSN     string
	MySQLDSN        string
	MigrationDir    string
	OpenAPIFile     string
	AuditBuffer     int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
}

func Load(prefix, serviceName, defaultAddr, defaultMigrationDir, defaultOpenAPIFile string) (Config, error) {
	cfg := Config{
		ServiceName:     serviceName,
		HTTPAddr:        getenv(prefix+"_HTTP_ADDR", defaultAddr),
		PostgresDSN:     os.Getenv(prefix + "_POSTGRES_DSN"),
		MySQLDSN:        os.Getenv(prefix + "_MYSQL_DSN"),
		MigrationDir:    getenv(prefix+"_MIGRATION_DIR", defaultMigrationDir),
		OpenAPIFile:     getenv(prefix+"_OPENAPI_FILE", defaultOpenAPIFile),
		AuditBuffer:     getenvInt("AUDIT_BUFFER", 256),
		ReadTimeout:     getenvDuration("HTTP_READ_TIMEOUT", 10*time.Second),
		WriteTimeout:    getenvDuration("HTTP_WRITE_TIMEOUT", 15*time.Second),
		IdleTimeout:     getenvDuration("HTTP_IDLE_TIMEOUT", 60*time.Second),
		ShutdownTimeout: getenvDuration("SHUTDOWN_TIMEOUT", 10*time.Second),
	}
	if cfg.PostgresDSN == "" {
		return Config{}, fmt.Errorf("%s_POSTGRES_DSN is required", prefix)
	}
	if cfg.MySQLDSN == "" {
		return Config{}, fmt.Errorf("%s_MYSQL_DSN is required", prefix)
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func getenvDuration(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}
