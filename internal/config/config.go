package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

// AppendFsync controls how often the AOF is synced to stable storage (ADR 0005).
type AppendFsync string

const (
	AppendFsyncAlways   AppendFsync = "always"
	AppendFsyncEverysec AppendFsync = "everysec"
	AppendFsyncNo       AppendFsync = "no"
)

// Config holds runtime flags for kitekvd.
type Config struct {
	Addr         string
	MaxConns     int
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	AOFPath      string
	AppendFsync  AppendFsync
	MetricsAddr  string // e.g. ":2112"; empty disables /metrics (ADR 0006)
	LogJSON      bool   // structured JSON logs when true
	MaxKeys      int    // 0 = unlimited; when set, SET evicts another key (allkeys-random style)
}

// jsonConfig is optional file overlay (see config.sample.json).
type jsonConfig struct {
	Addr         *string `json:"addr"`
	MaxConns     *int    `json:"max_conns"`
	ReadTimeout  *string `json:"read_timeout"`
	WriteTimeout *string `json:"write_timeout"`
	AOFPath      *string `json:"aof_path"`
	AppendFsync  *string `json:"append_fsync"`
	MetricsAddr  *string `json:"metrics_addr"`
	LogJSON      *bool   `json:"log_json"`
	MaxKeys      *int    `json:"max_keys"`
}

// Load builds configuration: defaults → optional JSON file → environment (env wins).
func Load(configFile string) (Config, error) {
	cfg := hardcodedDefaults()
	if err := mergeJSONFile(&cfg, configFile); err != nil {
		return Config{}, err
	}
	mergeEnv(&cfg)
	normalize(&cfg)
	return cfg, nil
}

func hardcodedDefaults() Config {
	return Config{
		Addr:         ":6379",
		MaxConns:     10000,
		ReadTimeout:  5 * time.Minute,
		WriteTimeout: time.Minute,
		AppendFsync:  AppendFsyncEverysec,
	}
}

func mergeJSONFile(cfg *Config, path string) error {
	if path == "" {
		return nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("config file %q: %w", path, err)
	}
	var j jsonConfig
	if err := json.Unmarshal(b, &j); err != nil {
		return fmt.Errorf("config file %q: %w", path, err)
	}
	if j.Addr != nil {
		cfg.Addr = *j.Addr
	}
	if j.MaxConns != nil && *j.MaxConns > 0 {
		cfg.MaxConns = *j.MaxConns
	}
	if j.ReadTimeout != nil {
		if d, err := time.ParseDuration(*j.ReadTimeout); err == nil {
			cfg.ReadTimeout = d
		}
	}
	if j.WriteTimeout != nil {
		if d, err := time.ParseDuration(*j.WriteTimeout); err == nil {
			cfg.WriteTimeout = d
		}
	}
	if j.AOFPath != nil {
		cfg.AOFPath = *j.AOFPath
	}
	if j.AppendFsync != nil {
		cfg.AppendFsync = AppendFsync(*j.AppendFsync)
	}
	if j.MetricsAddr != nil {
		cfg.MetricsAddr = *j.MetricsAddr
	}
	if j.LogJSON != nil {
		cfg.LogJSON = *j.LogJSON
	}
	if j.MaxKeys != nil && *j.MaxKeys >= 0 {
		cfg.MaxKeys = *j.MaxKeys
	}
	return nil
}

func mergeEnv(cfg *Config) {
	if v := os.Getenv("KITEKV_ADDR"); v != "" {
		cfg.Addr = v
	}
	if v := os.Getenv("KITEKV_MAX_CONNS"); v != "" {
		if n := parseInt(v); n > 0 {
			cfg.MaxConns = n
		}
	}
	if v := os.Getenv("KITEKV_READ_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.ReadTimeout = d
		}
	}
	if v := os.Getenv("KITEKV_WRITE_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.WriteTimeout = d
		}
	}
	if v := os.Getenv("KITEKV_AOF_PATH"); v != "" {
		cfg.AOFPath = v
	}
	if v := os.Getenv("KITEKV_APPEND_FSYNC"); v != "" {
		cfg.AppendFsync = AppendFsync(v)
	}
	if v, ok := os.LookupEnv("KITEKV_METRICS_ADDR"); ok {
		cfg.MetricsAddr = v
	}
	if v := os.Getenv("KITEKV_LOG_JSON"); v != "" {
		cfg.LogJSON = v == "1" || strings.EqualFold(v, "true")
	}
	if v := os.Getenv("KITEKV_MAX_KEYS"); v != "" {
		if n := parseInt(v); n >= 0 {
			cfg.MaxKeys = n
		}
	}
}

func normalize(cfg *Config) {
	switch cfg.AppendFsync {
	case AppendFsyncAlways, AppendFsyncEverysec, AppendFsyncNo:
	default:
		cfg.AppendFsync = AppendFsyncEverysec
	}
}

func parseInt(v string) int {
	var n int
	_, err := fmt.Sscanf(v, "%d", &n)
	if err != nil {
		return -1
	}
	return n
}
