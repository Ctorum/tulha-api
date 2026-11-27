package api

import "github.com/joho/godotenv"

func LoadSettings() {
	godotenv.Load()
}
