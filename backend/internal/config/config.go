package config

import (
	"os"
)

func LoadConfig() {
	// TODO: Load .env and DB settings
	_ = os.Getenv("DATABASE_URL")
}