package config

import (
	"os"

	"github.com/joho/godotenv"
)

func LoadEnv()            { _ = godotenv.Load() }
func Env(k string) string { return os.Getenv(k) }
