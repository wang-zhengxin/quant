package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	SaaS     SaaSConfig     `yaml:"saas"`
	Agent    AgentConfig    `yaml:"agent"`
	Exchange ExchangeConfig `yaml:"exchange"`
}

type SaaSConfig struct {
	BaseURL  string `yaml:"base_url"`
	Email    string `yaml:"email"`
	Password string `yaml:"password"`
}

type AgentConfig struct {
	Version              string        `yaml:"version"`
	HeartbeatInterval    time.Duration `yaml:"-"`
	HeartbeatIntervalRaw string        `yaml:"heartbeat_interval"`
	ReconnectMinDelay    time.Duration `yaml:"-"`
	ReconnectMinDelayRaw string        `yaml:"reconnect_min_delay"`
	ReconnectMaxDelay    time.Duration `yaml:"-"`
	ReconnectMaxDelayRaw string        `yaml:"reconnect_max_delay"`
}

type ExchangeConfig struct {
	Mode           string  `yaml:"mode"`
	InitialUSDT    float64 `yaml:"initial_usdt"`
	InitialBTC     float64 `yaml:"initial_btc"`
	SimulatedPrice float64 `yaml:"simulated_price"`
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
	if err := cfg.normalize(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func defaultConfig() *Config {
	return &Config{
		Agent: AgentConfig{
			Version:              "local-agent-sim/0.1.0",
			HeartbeatIntervalRaw: "30s",
			ReconnectMinDelayRaw: "1s",
			ReconnectMaxDelayRaw: "30s",
		},
		Exchange: ExchangeConfig{Mode: "simulated", InitialUSDT: 10000, SimulatedPrice: 65000},
	}
}

func (c *Config) normalize() error {
	if c.SaaS.BaseURL == "" {
		return fmt.Errorf("saas.base_url is required")
	}
	if c.SaaS.Email == "" || c.SaaS.Password == "" {
		return fmt.Errorf("saas.email and saas.password are required")
	}
	if c.Agent.Version == "" {
		c.Agent.Version = "local-agent-sim/0.1.0"
	}
	var err error
	c.Agent.HeartbeatInterval, err = parseDuration(c.Agent.HeartbeatIntervalRaw, 30*time.Second)
	if err != nil {
		return fmt.Errorf("agent.heartbeat_interval: %w", err)
	}
	c.Agent.ReconnectMinDelay, err = parseDuration(c.Agent.ReconnectMinDelayRaw, time.Second)
	if err != nil {
		return fmt.Errorf("agent.reconnect_min_delay: %w", err)
	}
	c.Agent.ReconnectMaxDelay, err = parseDuration(c.Agent.ReconnectMaxDelayRaw, 30*time.Second)
	if err != nil {
		return fmt.Errorf("agent.reconnect_max_delay: %w", err)
	}
	if c.Agent.ReconnectMaxDelay < c.Agent.ReconnectMinDelay {
		c.Agent.ReconnectMaxDelay = c.Agent.ReconnectMinDelay
	}
	if c.Exchange.Mode == "" {
		c.Exchange.Mode = "simulated"
	}
	if c.Exchange.Mode != "simulated" {
		return fmt.Errorf("unsupported exchange.mode %q", c.Exchange.Mode)
	}
	if c.Exchange.SimulatedPrice <= 0 {
		c.Exchange.SimulatedPrice = 65000
	}
	return nil
}

func parseDuration(raw string, fallback time.Duration) (time.Duration, error) {
	if raw == "" {
		return fallback, nil
	}
	value, err := time.ParseDuration(raw)
	if err != nil {
		return 0, err
	}
	if value <= 0 {
		return fallback, nil
	}
	return value, nil
}
