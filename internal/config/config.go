package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type Config struct {
	DefaultVault string           `toml:"default_vault"`
	Vaults       map[string]Vault `toml:"vaults"`
}

type Vault struct {
	Path string `toml:"path"`
}

func ConfigDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "fmq")
}

func ConfigPath() string {
	return filepath.Join(ConfigDir(), "config.toml")
}

func Load() (*Config, error) {
	path := ConfigPath()
	cfg := &Config{
		Vaults: make(map[string]Vault),
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		return cfg, nil
	}

	if _, err := toml.DecodeFile(path, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	return cfg, nil
}

func Save(cfg *Config) error {
	dir := ConfigDir()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	f, err := os.OpenFile(ConfigPath(), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	if err := toml.NewEncoder(f).Encode(cfg); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func (c *Config) DefaultPath() string {
	if c.DefaultVault == "" {
		return ""
	}
	v, ok := c.Vaults[c.DefaultVault]
	if !ok {
		return ""
	}
	return v.Path
}
