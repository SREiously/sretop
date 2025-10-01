package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
)

type APIKey struct {
	Name    string `json:"name"`
	Key     string `json:"key"`
	Enabled bool   `json:"enabled"`
}

type Config struct {
	Keys []APIKey
}

func getConfigDir() string {
	if runtime.GOOS == "windows" {
		appData := os.Getenv("APPDATA")
		if appData == "" {
			appData = "."
		}
		return filepath.Join(appData, "sretop")
	}

	home := os.Getenv("HOME")
	if home == "" {
		home = "."
	}
	return filepath.Join(home, ".sretop")
}

func ensureConfigDir() error {
	dir := getConfigDir()

	return os.MkdirAll(dir, 0700)
}

func getConfigFilePath() string {
	return filepath.Join(getConfigDir(), ".config")
}

func readConfig() (Config, error) {
	cfg := Config{}
	path := getConfigFilePath()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func writeConfig(cfg Config) error {
	path := getConfigFilePath()
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}
