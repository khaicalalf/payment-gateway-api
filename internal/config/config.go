package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)


type Config struct {
	Env string
	Port string
	DBDriver string
	DBSource string


	MidtransServerKey string
	MidtransBaseURL string


	XenditAPIKey string
	XenditBaseURL string
}


func Load() Config {
	_ = godotenv.Load()
	cfg := Config{
	Env: env("APP_ENV", "development"),
	Port: env("PORT", "8080"),
	DBDriver: env("DB_DRIVER", "sqlite"),
	DBSource: env("DB_SOURCE", "file:payment.db?cache=shared&mode=rwc"),


	MidtransServerKey: env("MIDTRANS_SERVER_KEY", ""),
	MidtransBaseURL: env("MIDTRANS_BASE_URL", "https://api.sandbox.midtrans.com"),


	XenditAPIKey: env("XENDIT_API_KEY", ""),
	XenditBaseURL: env("XENDIT_BASE_URL", "https://api.xendit.co"),
	}
	log.Printf("[config] env=%s port=%s db=%s", cfg.Env, cfg.Port, cfg.DBDriver)
	return cfg
}


func (c Config) HTTPAddr() string { return fmt.Sprintf(":%s", c.Port) }


func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" { return v }
	return fallback
}