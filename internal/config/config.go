package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	APIID             int
	APIHash           string
	Phone             string
	Password          string
	BotToken          string
	DatabaseURL       string
	SessionPath       string
	OwnerIDs          map[int64]struct{}
	HTTPAddr          string
	DownloadDirectory string
}

func Load() (Config, error) {
	apiID, err := strconv.Atoi(strings.TrimSpace(os.Getenv("TELEGRAM_API_ID")))
	if err != nil || apiID == 0 {
		return Config{}, fmt.Errorf("TELEGRAM_API_ID is required")
	}
	apiHash := strings.TrimSpace(os.Getenv("TELEGRAM_API_HASH"))
	if apiHash == "" {
		return Config{}, fmt.Errorf("TELEGRAM_API_HASH is required")
	}
	phone := strings.TrimSpace(os.Getenv("TELEGRAM_PHONE"))
	if phone == "" {
		return Config{}, fmt.Errorf("TELEGRAM_PHONE is required")
	}
	owners := map[int64]struct{}{}
	for _, value := range strings.Split(os.Getenv("OWNER_IDS"), ",") {
		if value = strings.TrimSpace(value); value != "" {
			id, parseErr := strconv.ParseInt(value, 10, 64)
			if parseErr == nil {
				owners[id] = struct{}{}
			}
		}
	}
	sessionPath := strings.TrimSpace(os.Getenv("MTPROTO_SESSION_PATH"))
	if sessionPath == "" {
		sessionPath = "./data/musi.session"
	}
	httpAddr := strings.TrimSpace(os.Getenv("HTTP_ADDR"))
	if httpAddr == "" {
		httpAddr = ":8080"
	}
	return Config{
		APIID: apiID, APIHash: apiHash, Phone: phone,
		Password:    os.Getenv("TELEGRAM_2FA_PASSWORD"),
		BotToken:    strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN")),
		DatabaseURL: strings.TrimSpace(os.Getenv("SUPABASE_DATABASE_URL")),
		SessionPath: sessionPath, OwnerIDs: owners, HTTPAddr: httpAddr,
		DownloadDirectory: "./data/downloads",
	}, nil
}
