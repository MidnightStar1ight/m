package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL             string
	HTTPAddress             string
	QualificationCategoryID int
}

func Load() (Config, error) {
	_ = godotenv.Load()
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	address := os.Getenv("HTTP_ADDRESS")
	if address == "" {
		address = ":8080"
	}
	qualificationID := 7 // ID перечисления в поставляемом наборе фикстур.
	if value := os.Getenv("QUALIFICATION_CATEGORY_ID"); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 32)
		if err != nil || parsed <= 0 {
			return Config{}, fmt.Errorf("QUALIFICATION_CATEGORY_ID must be a positive int32")
		}
		qualificationID = int(parsed)
	}
	return Config{DatabaseURL: databaseURL, HTTPAddress: address, QualificationCategoryID: qualificationID}, nil
}

func DatabaseTimeout() time.Duration { return 10 * time.Second }
