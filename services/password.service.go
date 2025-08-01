package services

import (
	"crypto/rand"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

type PasswordService struct {
	Cost int // bcrypt cost factor
}

func NewPasswordService() *PasswordService {
	return &PasswordService{
		Cost: bcrypt.DefaultCost, // Default cost is 10
	}
}

// HashPassword creates a secure hash of the password using bcrypt with automatic salt generation
func (s *PasswordService) HashPassword(password string) (string, error) {
	// bcrypt automatically generates a unique salt for each password
	// The salt is included in the returned hash
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), s.Cost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}
	return string(hashedPassword), nil
}

// ComparePassword compares a plain text password with a hashed password
func (s *PasswordService) ComparePassword(hashedPassword, password string) bool {
	// bcrypt.CompareHashAndPassword extracts the salt from the hash and compares
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

// GenerateSecurePassword generates a cryptographically secure random password
func (s *PasswordService) GenerateSecurePassword(length int) (string, error) {
	if length < 8 {
		return "", fmt.Errorf("password length must be at least 8 characters")
	}

	// Character sets for password generation
	lowercase := "abcdefghijklmnopqrstuvwxyz"
	uppercase := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	numbers := "0123456789"
	special := "!@#$%^&*()_+-=[]{}|;:,.<>?"

	// Combine all character sets
	charset := lowercase + uppercase + numbers + special

	// Generate random bytes
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}

	// Convert bytes to password characters
	password := make([]byte, length)
	for i := 0; i < length; i++ {
		password[i] = charset[int(bytes[i])%len(charset)]
	}

	return string(password), nil
}

// SetCost allows you to adjust the bcrypt cost factor
// Higher cost = more secure but slower
// Recommended range: 10-15 (default is 10)
func (s *PasswordService) SetCost(cost int) error {
	if cost < bcrypt.MinCost || cost > bcrypt.MaxCost {
		return fmt.Errorf("cost must be between %d and %d", bcrypt.MinCost, bcrypt.MaxCost)
	}
	s.Cost = cost
	return nil
}
