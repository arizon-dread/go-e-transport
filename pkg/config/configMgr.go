package config

import (
	"log"
	"os"

	"github.com/arizon-dread/go-e-transport/models"
	"gopkg.in/yaml.v3"
)

var config models.Config

// LoadConfig is run by the initFunction and exits if it fails.
// If app starts, config is loaded.
func LoadConfig() {
	confFile, err := os.ReadFile("./conf/config.yaml")
	if err != nil {
		log.Fatalf("Failed to read config, %v", err)
	}
	err = yaml.Unmarshal(confFile, &config)
	if err != nil {
		log.Fatalf("unable to unmarshal config.yaml into go struct, %v", err)
	}
}

func GetConfig() models.Config {
	return config
}
