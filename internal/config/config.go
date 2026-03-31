package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Config struct {
	Db_url            string `json:"db_url"`
	Current_user_name string `json:"current_user_name"`
}

const configFileName = ".gatorconfig.json"

func getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()

	if err != nil {
		return "", errors.New("Error geting home directory")
	}

	path := filepath.Join(homeDir, configFileName)

	return path, nil
}

func write(cfg Config) error {
	path, err := getConfigFilePath()

	if err != nil {
		return errors.New("Error getting file path for config file")
	}

	file, err := os.Create(path)
	if err != nil {
		return errors.New("Error creating file variable")
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	err = encoder.Encode(cfg)
	if err != nil {
		return errors.New("Error ecoding json data for config file")
	}

	return nil
}

func Read() (Config, error) {
	config := Config{}

	path, err := getConfigFilePath()

	if err != nil {
		return Config{}, errors.New("Error getting file path for config file")
	}

	data, err := os.ReadFile(path)

	if err != nil {
		return Config{}, errors.New("Error reading data from config file")
	}

	err = json.Unmarshal(data, &config)

	if err != nil {
		return Config{}, errors.New("Error unmarshaling config file data")
	}

	return config, nil
}

func (c Config) SetUser(user string) error {
	c.Current_user_name = user

	err := write(c)

	return err
}
