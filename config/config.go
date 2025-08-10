package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type SMTPConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	Sender   string `json:"sender"`
	Enable   bool   `json:"enable"`
}

type Config struct {
	DBConnectionString string     `json:"db_connection_string"`
	Port               string     `json:"port"`
	JWTSecret          string     `json:"jwt_secret"`
	APIBasePath        string     `json:"api_base_path"`
	DBName             string     `json:"db_name"`
	DBClient           string     `json:"db_client"`
	SMTP               SMTPConfig `json:"smtp"`
	Hostname           string     `json:"hostname"`
}

var AppConfig *Config

func LoadConfig() error {
	env := os.Getenv("GO_ENV")
	if env == "" {
		env = "development"
	}

	// Try a few paths to find the config file.
	// This helps with running tests from different directories.
	paths := []string{
		"config/%s.json",
		"../config/%s.json",
	}

	var file *os.File
	var err error
	for _, p := range paths {
		configFile := fmt.Sprintf(p, env)
		file, err = os.Open(configFile)
		if err == nil {
			break
		}
	}

	if err != nil {
		return err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	AppConfig = &Config{}
	err = decoder.Decode(AppConfig)
	if err != nil {
		return err
	}

	return nil
}
