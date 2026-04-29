package config

import (
	"fmt"
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

type Config struct {
	AppRole  string         `yaml:"app_role"`
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Redis    RedisConfig    `yaml:"redis"`
	JWT      JWTConfig      `yaml:"jwt"`
	Engine   EngineConfig   `yaml:"engine"`
}

type ServerConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type DatabaseConfig struct {
	DSN string `yaml:"dsn"`
}

type RedisConfig struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type JWTConfig struct {
	Issuer       string `yaml:"issuer"`
	Secret       string `yaml:"secret"`
	ExpiresHours int    `yaml:"expires_hours"`
}

type EngineConfig struct {
	Enabled            bool   `yaml:"enabled"`
	CronSpec           string `yaml:"cron_spec"`
	BarIntervalSeconds int    `yaml:"bar_interval_seconds"`
	SeedBars           bool   `yaml:"seed_bars"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	cfg := defaultConfig()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	applyEnv(cfg)
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func defaultConfig() *Config {
	return &Config{
		AppRole: "dev",
		Server:  ServerConfig{Host: "127.0.0.1", Port: 8080},
		JWT:     JWTConfig{Issuer: "quantsaas", ExpiresHours: 168},
		Engine:  EngineConfig{Enabled: true, CronSpec: "*/1 * * * *", BarIntervalSeconds: 60, SeedBars: true},
	}
}

func applyEnv(cfg *Config) {
	if value := os.Getenv("QUANTSAAS_DATABASE_DSN"); value != "" {
		cfg.Database.DSN = value
	}
	if value := os.Getenv("QUANTSAAS_REDIS_ADDR"); value != "" {
		cfg.Redis.Addr = value
	}
	if value := os.Getenv("QUANTSAAS_REDIS_PASSWORD"); value != "" {
		cfg.Redis.Password = value
	}
	if value := os.Getenv("QUANTSAAS_JWT_SECRET"); value != "" {
		cfg.JWT.Secret = value
	}
	if value := os.Getenv("QUANTSAAS_ENGINE_ENABLED"); value != "" {
		if parsed, err := strconv.ParseBool(value); err == nil {
			cfg.Engine.Enabled = parsed
		}
	}
}

func (c *Config) Validate() error {
	if c.AppRole != "saas" && c.AppRole != "lab" && c.AppRole != "dev" {
		return fmt.Errorf("invalid app_role %q", c.AppRole)
	}
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port %d", c.Server.Port)
	}
	if c.Database.DSN == "" {
		return fmt.Errorf("database.dsn is required")
	}
	if c.Redis.Addr == "" {
		return fmt.Errorf("redis.addr is required")
	}
	if c.JWT.Secret == "" {
		return fmt.Errorf("jwt.secret is required")
	}
	if c.JWT.ExpiresHours <= 0 {
		return fmt.Errorf("jwt.expires_hours must be positive")
	}
	if c.Engine.CronSpec == "" {
		return fmt.Errorf("engine.cron_spec is required")
	}
	if c.Engine.BarIntervalSeconds <= 0 {
		return fmt.Errorf("engine.bar_interval_seconds must be positive")
	}
	return nil
}

func (c *Config) Addr() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port)
}
