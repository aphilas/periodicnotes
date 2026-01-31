package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	VaultPath     string `json:"vaultPath"`
	DailyPath     string `json:"dailyPath"`
	WeeklyPath    string `json:"weeklyPath"`
	MonthlyPath   string `json:"monthlyPath"`
	QuarterlyPath string `json:"quarterlyPath"`
	YearlyPath    string `json:"yearlyPath"`
	Editor        string `json:"editor"`
}

func Load() (*Config, error) {
	configPath := getConfigPath()

	cfg := &Config{}

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, err
	}

	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func getConfigPath() string {
	configDir := os.Getenv("XDG_CONFIG_HOME")
	if configDir == "" {
		home, _ := os.UserHomeDir()
		configDir = filepath.Join(home, ".config")
	}
	return filepath.Join(configDir, "periodicnotes", "config.json")
}
