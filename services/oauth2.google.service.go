package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"gitlab.testiny.ir/mirror-map/backend/aaa_ms/config"
	"gitlab.testiny.ir/mirror-map/backend/aaa_ms/models"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type GoogleOAuth2Service struct {
	config      *oauth2.Config
	UserService *UserService
	JwtService  *JwtService
}

type GoogleUserInfo struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	Name          string `json:"name"`
	GivenName     string `json:"given_name"`
	FamilyName    string `json:"family_name"`
	Picture       string `json:"picture"`
	Locale        string `json:"locale"`
}

func NewGoogleOAuth2Service(userService *UserService, jwtService *JwtService) *GoogleOAuth2Service {
	conf := &oauth2.Config{
		ClientID:     config.APP_CONFIG.GOOGLE_CLIENT_ID,
		ClientSecret: config.APP_CONFIG.GOOGLE_CLIENT_SECRET,
		RedirectURL:  config.APP_CONFIG.GOOGLE_REDIRECT_URL,
		Scopes: []string{
			"https://www.googleapis.com/auth/userinfo.email",
			"https://www.googleapis.com/auth/userinfo.profile",
		},
		Endpoint: google.Endpoint,
	}

	return &GoogleOAuth2Service{
		config:      conf,
		UserService: userService,
		JwtService:  jwtService,
	}
}

func (s *GoogleOAuth2Service) GetAuthURL(state string) string {
	return s.config.AuthCodeURL(state, oauth2.AccessTypeOffline)
}

func (s *GoogleOAuth2Service) HandleCallback(ctx context.Context, code string) (*models.SignInOutput, error) {
	// Exchange authorization code for token
	token, err := s.config.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code for token: %w", err)
	}

	// Get user info from Google
	userInfo, err := s.getUserInfo(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}

	// Check if user exists in our database
	user, err := s.UserService.GetUserByEmail(ctx, userInfo.Email)
	if err != nil {
		// User doesn't exist, create new user
		user, err = s.createUserFromGoogleInfo(ctx, userInfo)
		if err != nil {
			return nil, fmt.Errorf("failed to create user: %w", err)
		}
	}

	// Generate JWT tokens
	jwtToken, err := s.JwtService.GenerateToken(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate JWT token: %w", err)
	}

	return &models.SignInOutput{
		User:  user,
		Token: jwtToken,
	}, nil
}

func (s *GoogleOAuth2Service) getUserInfo(ctx context.Context, token *oauth2.Token) (*GoogleUserInfo, error) {
	client := s.config.Client(ctx, token)

	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get user info, status: %d", resp.StatusCode)
	}

	var userInfo GoogleUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		return nil, fmt.Errorf("failed to decode user info: %w", err)
	}

	return &userInfo, nil
}

func (s *GoogleOAuth2Service) createUserFromGoogleInfo(ctx context.Context, userInfo *GoogleUserInfo) (*models.UserBS, error) {
	// Create user input from Google user info
	createUserInput := &models.CreateUserInput{
		Email:     userInfo.Email,
		FirstName: userInfo.GivenName,
		LastName:  userInfo.FamilyName,
	}

	user, err := s.UserService.CreateUser(ctx, createUserInput)
	if err != nil {
		return nil, err
	}

	return user, nil
}
