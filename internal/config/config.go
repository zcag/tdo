package config

import (
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type Config struct {
	MDPath        string `toml:"md_path"`
	TodoistToken  string `toml:"todoist_token"`
}

func Load() (*Config, error) {
	path := filepath.Join(xdgConfig(), "tdo", "config.toml")
	var cfg Config
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		if os.IsNotExist(err) {
			return &cfg, nil
		}
		return nil, err
	}
	// expand ~ in md_path
	if len(cfg.MDPath) >= 2 && cfg.MDPath[:2] == "~/" {
		cfg.MDPath = filepath.Join(os.Getenv("HOME"), cfg.MDPath[2:])
	}
	return &cfg, nil
}

func xdgConfig() string {
	if d := os.Getenv("XDG_CONFIG_HOME"); d != "" {
		return d
	}
	return filepath.Join(os.Getenv("HOME"), ".config")
}
