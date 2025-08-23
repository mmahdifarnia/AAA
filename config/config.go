package config

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	APP_ENV                   string `envconfig:"APP_ENV" default:"development"`
	APP_NAME                  string `envconfig:"APP_NAME" default:"aaa_ms"`
	GRPC_AAA_SERVER_ADDR      string `envconfig:"GRPC_AAA_SERVER_ADDR" default:"localhost:50051"`
	GRPC_TLS                  bool   `envconfig:"GRPC_TLS" default:"false"`
	MINIO_USER_PROFILE_BUCKET string `envconfig:"MINIO_USER_PROFILE_BUCKET" default:"user-profile"`
	MONGO_USER_COLL           string `envconfig:"MONGO_USER_COLL" default:"users"`
	MONGO_PASSWORD_RESET_COLL string `envconfig:"MONGO_PASSWORD_RESET_COLL" default:"password_reset_tokens"`
	MONGO_USER_DB             string `envconfig:"MONGO_USER_DB" default:"user_db"`
	// JWT Configuration
	JWT_SECRET_KEY             string `envconfig:"JWT_SECRET_KEY" default:"your-secret-key-change-this-in-production"`
	JWT_ACCESS_TOKEN_DURATION  string `envconfig:"JWT_ACCESS_TOKEN_DURATION" default:"15m"`
	JWT_REFRESH_TOKEN_DURATION string `envconfig:"JWT_REFRESH_TOKEN_DURATION" default:"7d"`
	// Password Security Configuration
	BCRYPT_COST int `envconfig:"BCRYPT_COST" default:"12"`
	// Google OAuth2 Configuration
	GOOGLE_CLIENT_ID     string `envconfig:"GOOGLE_CLIENT_ID" default:"100000000000-000000000000000000000.apps.googleusercontent.com"`
	GOOGLE_CLIENT_SECRET string `envconfig:"GOOGLE_CLIENT_SECRET" default:"000000000000000000000"`
	GOOGLE_REDIRECT_URL  string `envconfig:"GOOGLE_REDIRECT_URL" default:"http://localhost:8080/auth/google/callback"`
	//rabitmq
	RABBITMQ_URL string `envconfig:"RABBITMQ_URL" default:"amqp://guest:guest@localhost:5672/"`
	//redis
	REDIS_HOST     string `envconfig:"REDIS_HOST" default:"localhost"`
	REDIS_PORT     int    `envconfig:"REDIS_PORT" default:"6379"`
	REDIS_USERNAME string `envconfig:"REDIS_USERNAME" default:"default"`
	REDIS_PASSWORD string `envconfig:"REDIS_PASSWORD" default:"defaultpassword"`
	REDIS_DB       int    `envconfig:"REDIS_DB" default:"0"`
}

var APP_CONFIG Config

func InitializeEnviroment() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading api-gateway .env file")
	}

	err = envconfig.Process("", &APP_CONFIG)
	if err != nil {
		log.Fatal("Error processing environment variables:", err)
	}
}
