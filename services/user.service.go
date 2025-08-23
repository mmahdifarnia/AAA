package services

import (
	"context"
	"fmt"
	"time"

	"gitlab.testiny.ir/mirror-map/backend/aaa_ms/config"
	"gitlab.testiny.ir/mirror-map/backend/aaa_ms/models"
	"gitlab.testiny.ir/mirror-map/backend/minio"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type UserService struct {
	Coll            *mongo.Collection
	MinioService    *minio.MinioService
	PasswordService *PasswordService
}

func NewUserService(db *mongo.Database, minioService *minio.MinioService, passwordService *PasswordService) *UserService {
	coll := db.Collection(config.APP_CONFIG.MONGO_USER_COLL, options.Collection())

	// Create unique index on email field
	indexModel := mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := coll.Indexes().CreateOne(ctx, indexModel)
	if err != nil {
		// Log the error but don't fail the service creation
		// In production, you might want to handle this differently
		fmt.Printf("Warning: Failed to create unique index on email: %v\n", err)
	}

	return &UserService{
		Coll:            coll,
		MinioService:    minioService,
		PasswordService: passwordService,
	}
}

func (s *UserService) CreateUser(ctx context.Context, input *models.CreateUserInput) (*models.UserBS, error) {
	hashedPassword, err := s.PasswordService.HashPassword(input.Password)
	if err != nil {
		return nil, err
	}

	userBS := &models.UserBS{
		Username:  input.Username,
		FirstName: input.FirstName,
		LastName:  input.LastName,
		Email:     input.Email,
		Password:  hashedPassword,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	insertedID, err := s.Coll.InsertOne(ctx, userBS)
	if err != nil {
		// Check if it's a duplicate key error (email already exists)
		if mongo.IsDuplicateKeyError(err) {
			return nil, fmt.Errorf("email already exists")
		}
		return nil, err
	}

	userBS.ID = insertedID.InsertedID.(primitive.ObjectID)

	return userBS, nil
}

func (s *UserService) GetUserByID(ctx context.Context, id primitive.ObjectID) (*models.UserBS, error) {
	userBS := &models.UserBS{}
	err := s.Coll.FindOne(ctx, bson.M{"_id": id}).Decode(userBS)
	if err != nil {
		return nil, err
	}
	return userBS, nil
}

func (s *UserService) UpdateUser(ctx context.Context, input *models.UpdateUserInput) (*models.UserBS, error) {
	userBS := &models.UserBS{}
	filter := bson.M{"_id": input.ID}
	update := bson.M{
		"$set": func() bson.M {
			bsonM := bson.M{}
			if input.Username != "" {
				bsonM["username"] = input.Username
			}
			if input.FirstName != "" {
				bsonM["first_name"] = input.FirstName
			}
			if input.LastName != "" {
				bsonM["last_name"] = input.LastName
			}
			if input.Password != "" {
				bsonM["password"] = input.Password
			}
			if input.Email != "" {
				bsonM["email"] = input.Email
			}
			bsonM["updated_at"] = time.Now()
			return bsonM
		}(),
	}

	_, err := s.Coll.UpdateOne(ctx, filter, update)
	if err != nil {
		// Check if it's a duplicate key error (email already exists)
		if mongo.IsDuplicateKeyError(err) {
			return nil, fmt.Errorf("email already exists")
		}
		return nil, err
	}

	return userBS, nil
}

func (s *UserService) GetUserByEmailPassword(ctx context.Context, email string, password string) (*models.UserBS, error) {
	userBS, err := s.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	if !s.PasswordService.ComparePassword(userBS.Password, password) {
		return nil, fmt.Errorf("invalid password")
	}

	return userBS, nil
}

func (s *UserService) GetUserByEmail(ctx context.Context, email string) (*models.UserBS, error) {
	userBS := &models.UserBS{}
	err := s.Coll.FindOne(ctx, bson.M{"email": email}).Decode(userBS)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}
	return userBS, nil
}
