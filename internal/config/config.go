package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Config struct {
	Path              string `json:"-"`
	Password          string `json:"password"`
	Listen            string `json:"listen"`
	DataDir           string `json:"dataDir"`
	SessionHours      int    `json:"sessionHours"`
	LowStockThreshold int    `json:"lowStockThreshold"`
}

func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	c.Path = path
	if c.Password == "" {
		return nil, fmt.Errorf("password is required")
	}
	if c.Listen == "" {
		c.Listen = "127.0.0.1:8787"
	}
	if c.DataDir == "" {
		c.DataDir = "./data"
	}
	if c.SessionHours <= 0 {
		c.SessionHours = 168
	}
	if c.LowStockThreshold <= 0 {
		c.LowStockThreshold = 5
	}
	if err := os.MkdirAll(c.DataDir, 0o700); err != nil {
		return nil, fmt.Errorf("create dataDir: %w", err)
	}
	return &c, nil
}

// Save writes config.json (password plaintext, as requested).
func (c *Config) Save() error {
	if c.Path == "" {
		return fmt.Errorf("config path unknown")
	}
	out := struct {
		Password          string `json:"password"`
		Listen            string `json:"listen"`
		DataDir           string `json:"dataDir"`
		SessionHours      int    `json:"sessionHours"`
		LowStockThreshold int    `json:"lowStockThreshold"`
	}{
		Password:          c.Password,
		Listen:            c.Listen,
		DataDir:           c.DataDir,
		SessionHours:      c.SessionHours,
		LowStockThreshold: c.LowStockThreshold,
	}
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(c.Path, b, 0o600)
}

func (c *Config) DBPath() string {
	return filepath.Join(c.DataDir, "keys.db")
}

func (c *Config) SessionTTL() time.Duration {
	return time.Duration(c.SessionHours) * time.Hour
}
