package auth

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"math/big"

	"golang.org/x/crypto/bcrypt"
)

// ErrInvalidHash is returned when a password hash is invalid
var ErrInvalidHash = errors.New("invalid password hash")

// HashPassword hashes a password using bcrypt
func HashPassword(password string) (string, error) {
	// Generate a random salt cost between 10 and 14
	// Cost 12 is recommended for production
	cost := bcrypt.DefaultCost

	// If you want to dynamically set the cost based on environment:
	// costInt, _ := rand.Int(rand.Reader, big.NewInt(5))
	// cost = 10 + int(costInt)

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	if err != nil {
		return "", fmt.Errorf("hashing password: %w", err)
	}

	return string(hashed), nil
}

// CheckPassword verifies a password against its hash
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GenerateSalt generates a bcrypt salt with the specified cost
func GenerateSalt(cost int) (string, error) {
	// bcrypt generates its own salt internally
	// This function is just for documentation/extensibility
	return fmt.Sprintf("$%d$", cost), nil
}

// CompareHashAndPassword compares a password with a hash
// This is a wrapper around bcrypt.CompareHashAndPassword
func CompareHashAndPassword(password, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

// MinCost is the minimum bcrypt cost allowed
var MinCost = bcrypt.MinCost // 4

// MaxCost is the maximum bcrypt cost allowed
var MaxCost = bcrypt.MaxCost // 31

// HashAndCost returns the hashed password and the cost used
type HashAndCost struct {
	Hash    string
	Cost    int
	Version byte
}

// HashPasswordWithCost hashes a password with a specific cost
func HashPasswordWithCost(password string, cost int) (string, error) {
	if cost < MinCost || cost > MaxCost {
		return "", fmt.Errorf("cost must be between %d and %d", MinCost, MaxCost)
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	if err != nil {
		return "", fmt.Errorf("hashing password with cost %d: %w", cost, err)
	}

	return string(hashed), nil
}

// ParseHashCost parses the cost from a bcrypt hash string
func ParseHashCost(hash string) (int, error) {
	var cost int
	_, err := fmt.Sscanf(hash, "$%d$", &cost)
	if err != nil {
		return 0, fmt.Errorf("parsing hash cost: %w", err)
	}
	return cost, nil
}

// VerifyPasswordCost checks if the password hash uses an acceptable cost
func VerifyPasswordCost(hash string) (int, bool) {
	cost, err := ParseHashCost(hash)
	if err != nil {
		return 0, false
	}
	// Costs below 10 are considered weak, but we accept them for flexibility
	return cost, cost >= 4 && cost <= 31
}

// GenerateRandomPassword generates a random secure password
func GenerateRandomPassword(length int) (string, error) {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*()"
	password := make([]byte, length)

	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", fmt.Errorf("generating random password: %w", err)
		}
		password[i] = charset[n.Int64()]
	}

	return string(password), nil
}
