package rpc

import (
	"fmt"
	"log"

	"gitlab.testiny.ir/mirror-map/backend/aaa_ms/config"
	"gitlab.testiny.ir/mirror-map/backend/aaa_ms/services"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/aaa_pb"
	"gitlab.testiny.ir/mirror-map/backend/minio"
	"gitlab.testiny.ir/mirror-map/backend/redis"
	"go.mongodb.org/mongo-driver/mongo"
)

type AAAMicroServer struct {
	aaa_pb.UnimplementedAAAMicroServer
	UserService          *services.UserService
	JwtService           *services.JwtService
	ResetPasswordService *services.ResetPasswordService
}

func NewAAMicroServer(client *mongo.Client) *AAAMicroServer {
	db := client.Database(config.APP_CONFIG.MONGO_USER_DB)
	minioService, err := minio.NewMinioService(config.APP_CONFIG.MINIO_USER_PROFILE_BUCKET)

	passwordService := services.NewPasswordService()
	if err := passwordService.SetCost(config.APP_CONFIG.BCRYPT_COST); err != nil {
		log.Printf("Warning: Invalid bcrypt cost %d, using default cost", config.APP_CONFIG.BCRYPT_COST)
	}

	userService := services.NewUserService(db, minioService, passwordService)
	if err != nil {
		log.Fatalf("Failed to create file service: %v", err)
	}

	emailService, err := services.NewEmailService()
	if err != nil {
		log.Fatalf("Failed to create email service: %v", err)
	}

	redisClient, err := redis.NewRedisClient(
		fmt.Sprintf("%s:%d",
			config.APP_CONFIG.REDIS_HOST,
			config.APP_CONFIG.REDIS_PORT,
		),
		config.APP_CONFIG.REDIS_DB,
	)

	if err != nil {
		log.Fatalf("Failed to create redis client: %v", err)
	}

	resetPasswordService := services.NewResetPasswordService(
		userService,
		passwordService,
		emailService,
		redisClient,
	)

	jwtService := services.NewJwtService(userService)

	return &AAAMicroServer{
		UserService:          userService,
		JwtService:           jwtService,
		ResetPasswordService: resetPasswordService,
	}
}
