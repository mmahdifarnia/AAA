package rpc

import (
	"log"

	"github.com/visakm/aaa/config"
	"github.com/visakm/aaa/services"
	"github.com/visakm/grpc/protobuf/aaa_pb"
	"github.com/visakm/minio"
	"go.mongodb.org/mongo-driver/mongo"
)

type AAAMicroServer struct {
	aaa_pb.UnimplementedAAAMicroServer
	UserService *services.UserService
	JwtService  *services.JwtService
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

	return &AAAMicroServer{
		UserService: userService,
		JwtService:  services.NewJwtService(userService),
	}
}
