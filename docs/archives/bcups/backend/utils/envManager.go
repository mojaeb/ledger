package utils

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

//it returns the .env file values by key
func GetEnvProperty(key string, envFile *string) string {

	if envFile != nil {
		godotenv.Load(*envFile)
	} else {
		godotenv.Load()
	}

	return strings.TrimSpace(os.Getenv(key))
}
