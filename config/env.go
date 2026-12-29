package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

func init() {
	// Set up Viper for environment variable handling
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Try loading config.yaml first
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./")

	err := viper.ReadInConfig()
	if err != nil {
		// If config.yaml not found, try loading .env instead
		fmt.Println("config.yaml not found, trying .env file")
		viper.SetConfigName(".env")
		viper.SetConfigType("env")
		err = viper.ReadInConfig()
		if err != nil {
			fmt.Println("ERROR_READING_CONFIG_FILE", err)
			return
		}
	}
	fmt.Println("SUCCESS_READING_CONFIG_FILE")
}

func GetEnv(key, defaultValue string) string {
	// Prioritize environment variables (for Kubernetes Secrets)
	if val, found := os.LookupEnv(key); found {
		return val
	}

	// Fallback to Viper if the environment variable is not set
	readValue := viper.GetString(key)
	if readValue == "" {
		return defaultValue
	}
	return readValue
}

func Env(key string) string {
	// Prioritize environment variables (for Kubernetes Secrets)
	if val, found := os.LookupEnv(key); found {
		return val
	}
	return viper.GetString(key)
}
