package config

import (
	"os"
	"testing"
)

func TestConfigModesFromEnv(t *testing.T) {
	t.Setenv("APP_DB_MODE", "gorm")
	t.Setenv("APP_CACHE_MODE", "inmem")
	t.Setenv("APP_AUDIT_MODE", "noop")
	t.Setenv("APP_QUEUE_MODE", "dual")
	cfg := Load()
	if cfg.DBMode != "gorm" || cfg.CacheMode != "inmem" || cfg.AuditMode != "noop" || cfg.QueueMode != "dual" {
		t.Fatalf("unexpected modes: %+v", cfg)
	}
}

func TestConfigValidate_DefaultValid(t *testing.T) {
	cfg := Load()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid default config, got: %v", err)
	}
}

func TestConfigValidate_InvalidMode(t *testing.T) {
	cfg := Load()
	cfg.DBMode = "invalid"
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestConfigValidate_RequiresEndpointsByMode(t *testing.T) {
	cfg := Load()
	cfg.CacheMode = "redis"
	cfg.RedisAddr = ""
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected redis addr validation error")
	}

	cfg = Load()
	cfg.AuditMode = "sqlite"
	cfg.SQLiteDSN = ""
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected sqlite dsn validation error")
	}

	cfg = Load()
	cfg.QueueMode = "redis"
	cfg.RedisAddr = ""
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected queue redis addr validation error")
	}
}

func TestFileConfigLoad(t *testing.T) {
	tmp, err := os.CreateTemp(t.TempDir(), "cfg-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = tmp.WriteString("db_mode: gorm\ncache_mode: redis\naudit_mode: sqlite\nqueue_mode: dual\nredis_addr: localhost:6379\n")
	_ = tmp.Close()

	t.Setenv("CONFIG_FILE", tmp.Name())
	cfg := Load()
	if cfg.DBMode != "gorm" || cfg.CacheMode != "redis" || cfg.AuditMode != "sqlite" || cfg.QueueMode != "dual" {
		t.Fatalf("unexpected cfg: %+v", cfg)
	}
}

func TestLoad_PrioritizesEnvOverDefaults(t *testing.T) {
	t.Setenv("APP_DB_MODE", "native")
	t.Setenv("POSTGRES_DSN", "postgres://u:p@localhost:5432/db?sslmode=disable")
	cfg := Load()
	if cfg.DBMode != "native" {
		t.Fatalf("expected db mode native got %s", cfg.DBMode)
	}
	if cfg.PostgresDSN == "" {
		t.Fatal("expected postgres dsn from env")
	}
}
