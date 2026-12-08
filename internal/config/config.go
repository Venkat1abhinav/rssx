package config

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
)

type Config struct {
	DBURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

const feedConfig = ".gatorconfig.json"

func getConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	configPath := filepath.Join(home, feedConfig)

	return configPath, nil
}

func ReadConfig() (Config, error) {
	var config Config
	configPath, err := getConfigPath()
	if err != nil {
		return config, err
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return config, err
	}

	err = json.Unmarshal(data, &config)
	if err != nil {
		return config, err
	}

	return config, err
}

func PrintFile() error {
	configPath, err := getConfigPath()
	if err != nil {
		return err
	}
	file, err := os.Open(configPath)
	if err != nil {
		return err
	}

	if _, err := io.Copy(os.Stdout, file); err != nil {
		return err
	}
	return nil
}

func (c *Config) SetUser(name string) error {
	c.CurrentUserName = name

	err := write(*c)
	if err != nil {
		return err
	}

	return nil
}

func write(cfg Config) error {
	jsonFile, err := json.MarshalIndent(&cfg, "", " ")
	if err != nil {
		return err
	}

	configPath, err := getConfigPath()
	if err != nil {
		return err
	}

	if err := os.WriteFile(configPath, jsonFile, os.FileMode(os.O_RDWR)); err != nil {
		return err
	}

	return nil
}
