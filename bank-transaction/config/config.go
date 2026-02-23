package config

import (
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

const filePath = "config.yml"

// Config represents what we pull in from the 'xero:' key in config.yml.
type Config struct {
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
	AppPort      int    `yaml:"app_port"`
	OAuth2Config *oauth2.Config
}

func New() *Config {
	// Check that the file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		log.Println("Config file does not exist:", filePath)
		log.Fatalln(err)
	}
	configFile, err := os.ReadFile(filePath)
	if err != nil {
		log.Println("An error occurred while trying to read the config file:", filePath)
		log.Fatalln(err)
	}

	var config Config

	err = yaml.Unmarshal(configFile, &config)
	if err != nil {
		log.Println("Unable to parse contents of YAML config file:", filePath)
		log.Fatalln(err)
	}

	// Validate that the config has the required values
	validateConfig(&config)

	// Attempt to parse the YAML file for the details we need.
	return &config
}

func validateConfig(c *Config) {
	var fieldsMissing []string
	if c.ClientID == "" {
		fieldsMissing = append(fieldsMissing, "client_id")
	}
	if c.ClientSecret == "" {
		fieldsMissing = append(fieldsMissing, "client_secret")
	}
	if len(fieldsMissing) > 0 {
		log.Println("The follow fields appear to be missing from your config file:")
		for _, configKey := range fieldsMissing {
			log.Println("-", configKey)
		}
		log.Fatalln("Please ensure all required config values are present.")
	}
}
