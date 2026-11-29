package config

import (
	"os"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	Server struct {
		Port int `yaml:"port"`
	} `yaml:"server"`
	Logging struct {
		Level string `yaml:"level"`
	} `yaml:"logging"`
}

func LoadConfig() (*Config, error) {
	// Read the config.yaml file
	data, err := os.ReadFile("/k8s/config/config.yaml")
	if err != nil {
		return nil, err
	}

	// Unmarshal the YAML data into the Config struct
	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}
