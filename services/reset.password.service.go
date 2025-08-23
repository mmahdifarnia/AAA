package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.testiny.ir/mirror-map/backend/aaa_ms/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const RESET_TOKEN_EXPIRATION_TIME = 15 * time.Minute

type ResetPasswordService struct {
	PasswordService *PasswordService
	UserService     *UserService
	EmailService    *EmailService
	RedisClient     *redis.Client
}

func NewResetPasswordService(userService *UserService, passwordService *PasswordService, emailService *EmailService, redisClient *redis.Client) *ResetPasswordService {
	return &ResetPasswordService{
		UserService:     userService,
		PasswordService: passwordService,
		EmailService:    emailService,
		RedisClient:     redisClient,
	}
}

// Generate a cryptographically secure random token
func (s *ResetPasswordService) generateResetToken() (string, error) {
	// Create 32 bytes of random data
	bytes := make([]byte, 32)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}

	// Convert to hex string (64 characters)
	token := hex.EncodeToString(bytes)
	return token, nil
}

func (s *ResetPasswordService) createResetToken(ctx context.Context, userID string) (string, error) {
	token, err := s.generateResetToken()
	if err != nil {
		return "", err
	}

	err = s.RedisClient.Set(ctx, fmt.Sprintf("reset_password:%s", token), userID, RESET_TOKEN_EXPIRATION_TIME).Err()
	if err != nil {
		return "", fmt.Errorf("failed to set reset token in redis: %w", err)
	}

	return token, nil
}

func (s *ResetPasswordService) VerifyResetToken(ctx context.Context, token string) (string, error) {
	// Find token in database
	fmt.Println("token", token)

	resetToken, err := s.RedisClient.Get(ctx, fmt.Sprintf("reset_password:%s", token)).Result()

	if err != nil {
		return "", errors.New("invalid token")
	}

	return resetToken, nil
}

func (s *ResetPasswordService) ResetPassword(ctx context.Context, in *models.ResetPasswordInput) (bool, error) {
	userID, err := s.VerifyResetToken(ctx, in.Token)
	fmt.Println(in.Token)
	if err != nil {
		return false, err
	}

	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return false, fmt.Errorf("failed to convert userID to ObjectID: %w", err)
	}

	user, err := s.UserService.GetUserByID(ctx, userObjectID)
	if err != nil {
		return false, err
	}

	if user == nil {
		return false, fmt.Errorf("user not found")
	}

	hashedPassword, err := s.PasswordService.HashPassword(in.Password)
	if err != nil {
		return false, fmt.Errorf("failed to hash password: %w", err)
	}

	_, err = s.UserService.UpdateUser(ctx, &models.UpdateUserInput{
		ID:       userObjectID,
		Password: hashedPassword,
	})

	if err != nil {
		return false, err
	}

	return true, nil
}

func (s *ResetPasswordService) ForgetPassword(ctx context.Context, in *models.ForgetPasswordInput) (bool, error) {
	user, err := s.UserService.GetUserByEmail(ctx, in.Email)
	if err != nil {
		return false, fmt.Errorf("failed to get user by email: %w", err)
	}

	if user == nil {
		return false, fmt.Errorf("user not found")
	}

	resetToken, err := s.createResetToken(ctx, user.ID.Hex())
	if err != nil {
		return false, fmt.Errorf("failed to create reset token: %w", err)
	}

	err = s.EmailService.SendForgetPasswordToRabbitMQ(ctx, in.Email, resetToken)
	if err != nil {
		return false, err
	}
	return true, nil
}
