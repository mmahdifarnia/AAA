package services

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gitlab.testiny.ir/mirror-map/backend/aaa_ms/config"
	"gitlab.testiny.ir/mirror-map/backend/aaa_ms/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type JwtService struct {
	UserService *UserService
}

type JwtClaims struct {
	UserID    string `json:"user_id"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	TokenType string `json:"token_type"` // "access" or "refresh"
	jwt.RegisteredClaims
}

func NewJwtService(userService *UserService) *JwtService {
	return &JwtService{
		UserService: userService,
	}
}

func (s *JwtService) GenerateToken(ctx context.Context, user *models.UserBS) (*models.JwtToken, error) {
	// Generate Access Token
	accessToken, err := s.generateAccessToken(user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	// Generate Refresh Token
	refreshToken, err := s.generateRefreshToken(user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return &models.JwtToken{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *JwtService) generateAccessToken(user *models.UserBS) (string, error) {
	// Parse access token duration
	duration, err := time.ParseDuration(config.APP_CONFIG.JWT_ACCESS_TOKEN_DURATION)
	if err != nil {
		duration = 15 * time.Minute // fallback to 15 minutes
	}

	// Create claims
	claims := JwtClaims{
		UserID:    user.ID.Hex(),
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		TokenType: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    config.APP_CONFIG.APP_NAME,
			Subject:   user.ID.Hex(),
		},
	}

	// Create token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Sign token
	tokenString, err := token.SignedString([]byte(config.APP_CONFIG.JWT_SECRET_KEY))
	if err != nil {
		return "", fmt.Errorf("failed to sign access token: %w", err)
	}

	return tokenString, nil
}

func (s *JwtService) generateRefreshToken(user *models.UserBS) (string, error) {
	// Parse refresh token duration
	duration, err := time.ParseDuration(config.APP_CONFIG.JWT_REFRESH_TOKEN_DURATION)
	if err != nil {
		duration = 7 * 24 * time.Hour // fallback to 7 days
	}

	// Create claims
	claims := JwtClaims{
		UserID:    user.ID.Hex(),
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		TokenType: "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    config.APP_CONFIG.APP_NAME,
			Subject:   user.ID.Hex(),
		},
	}

	// Create token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Sign token
	tokenString, err := token.SignedString([]byte(config.APP_CONFIG.JWT_SECRET_KEY))
	if err != nil {
		return "", fmt.Errorf("failed to sign refresh token: %w", err)
	}

	return tokenString, nil
}

// ValidateToken validates a JWT token and returns the claims
func (s *JwtService) ValidateToken(tokenString string) (*JwtClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JwtClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(config.APP_CONFIG.JWT_SECRET_KEY), nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if claims, ok := token.Claims.(*JwtClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

// GetUserFromToken extracts user information from a valid token
func (s *JwtService) GetUserFromToken(tokenString string) (*models.UserBS, error) {
	claims, err := s.ValidateToken(tokenString)
	if err != nil {
		return nil, err
	}

	// Convert string ID back to ObjectID
	objectID, err := primitive.ObjectIDFromHex(claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID in token: %w", err)
	}

	// You can either return the user from claims or fetch from database
	// For now, returning user data from claims
	user := &models.UserBS{
		ID:        objectID,
		Email:     claims.Email,
		FirstName: claims.FirstName,
		LastName:  claims.LastName,
	}

	return user, nil
}

func (s *JwtService) SignIn(ctx context.Context, in *models.SignInInput) (*models.SignInOutput, error) {
	user, err := s.UserService.GetUserByEmailPassword(ctx, in.Email, in.Password)
	if err != nil {
		return nil, err
	}

	token, err := s.GenerateToken(ctx, user)
	if err != nil {
		return nil, err
	}

	return &models.SignInOutput{
		User:  user,
		Token: token,
	}, nil
}

func (s *JwtService) SignUp(ctx context.Context, in *models.SignUpInput) (*models.SignUpOutput, error) {
	user, err := s.UserService.CreateUser(ctx, &models.CreateUserInput{
		Email:     in.Email,
		Password:  in.Password,
		FirstName: in.FirstName,
		LastName:  in.LastName,
	})
	if err != nil {
		return nil, err
	}

	token, err := s.GenerateToken(ctx, user)
	if err != nil {
		return nil, err
	}

	return &models.SignUpOutput{
		User:  user,
		Token: token,
	}, nil
}

func (s *JwtService) RefreshToken(ctx context.Context, in *models.RefreshTokenInput) (*models.RefreshTokenOutput, error) {
	// Validate the refresh token
	claims, err := s.ValidateToken(in.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	// Ensure it's a refresh token
	if claims.TokenType != "refresh" {
		return nil, fmt.Errorf("token is not a refresh token")
	}

	// Get user from claims or database
	user, err := s.GetUserFromToken(in.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("failed to get user from token: %w", err)
	}

	// Generate new tokens
	newTokens, err := s.GenerateToken(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate new tokens: %w", err)
	}

	return &models.RefreshTokenOutput{
		Token: newTokens,
	}, nil
}
