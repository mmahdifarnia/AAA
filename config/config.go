package config

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	APP_ENV                    string `envconfig:"APP_ENV" default:"development"`
	APP_NAME                   string `envconfig:"APP_NAME" default:"aaa_ms"`
	GRPC_AAA_SERVER_ADDR       string `envconfig:"GRPC_AAA_SERVER_ADDR" default:"localhost:50051"`
	GRPC_SERVER_CERT_FILE      string `envconfig:"GRPC_SERVER_CERT_FILE" default:"/home/mahdi/Projects/Mirror-Map/Backend/certs/server_cert.pem"`
	GRPC_SERVER_KEY_FILE       string `envconfig:"GRPC_SERVER_KEY_FILE" default:"/home/mahdi/Projects/Mirror-Map/Backend/certs/server_key.pem"`
	GRPC_CA_FILE               string `envconfig:"GRPC_CA_FILE" default:"/home/mahdi/Projects/Mirror-Map/Backend/certs/ca_cert.pem"`
	GRPC_TLS                   bool   `envconfig:"GRPC_TLS" default:"false"`
	MONGODB_USER_COLL          string `envconfig:"MONGODB_USER_COLL" default:"users"`
	MONGODB_USER_DB            string `envconfig:"MONGODB_USER_DB" default:"user_db"`
	MONGODB_URI                string `envconfig:"MONGODB_URI" default:"mongodb://localhost:27017"`
	JWT_SECRET_KEY             string `envconfig:"JWT_SECRET_KEY" default:"your-secret-key-change-this-in-production"`
	JWT_ACCESS_TOKEN_DURATION  string `envconfig:"JWT_ACCESS_TOKEN_DURATION" default:"15m"`
	JWT_REFRESH_TOKEN_DURATION string `envconfig:"JWT_REFRESH_TOKEN_DURATION" default:"7d"`
	BCRYPT_COST                int    `envconfig:"BCRYPT_COST" default:"12"`
	GOOGLE_CLIENT_ID           string `envconfig:"GOOGLE_CLIENT_ID" default:"100000000000-000000000000000000000.apps.googleusercontent.com"`
	GOOGLE_CLIENT_SECRET       string `envconfig:"GOOGLE_CLIENT_SECRET" default:"000000000000000000000"`
	GOOGLE_REDIRECT_URL        string `envconfig:"GOOGLE_REDIRECT_URL" default:"http://localhost:8080/auth/google/callback"`
	RABBITMQ_URL               string `envconfig:"RABBITMQ_URL" default:"amqp://guest:guest@localhost:5672/"`
	REDIS_HOST                 string `envconfig:"REDIS_HOST" default:"localhost"`
	REDIS_PORT                 int    `envconfig:"REDIS_PORT" default:"6379"`
	REDIS_USERNAME             string `envconfig:"REDIS_USERNAME" default:"default"`
	REDIS_PASSWORD             string `envconfig:"REDIS_PASSWORD" default:"defaultpassword"`
	REDIS_DB                   int    `envconfig:"REDIS_DB" default:"0"`
}

var APP_CONFIG Config

func InitializeEnviroment() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading api-gateway .env file", err)
	}

	err = envconfig.Process("", &APP_CONFIG)
	if err != nil {
		log.Fatal("Error processing environment variables:", err)
	}
}
