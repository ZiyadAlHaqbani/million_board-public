package config

import (
	"crypto/rand"
	"log"
	"os"
)

var (
	MongoURI    string
	JwtSecret   string
	Port        string
	PlayerQuota string
)

func Load() {
	MongoURI = getEnv("MONGO_URI", "mongodb://127.0.0.1:27017")
	JwtSecret = os.Getenv("JWT_SECRET")
	if JwtSecret == "" {
		log.Printf("Warning: JWT_SECRET is not set, using a random one. Players will be logged out on every restart")
		JwtSecret = rand.Text()
	}
	Port = getEnv("PORT", "7777")

	log.Printf("Environment variables loaded successfully")
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	if fallback == "" {
		log.Panicf("required environment variable %s not set", key)
	}
	return fallback
}
