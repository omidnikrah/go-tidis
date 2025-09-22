package auth

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

type AuthManager interface {
	Authenticate(username, password string) (string, error)
	ValidateSession(token string) bool
}

type AuthManagerImpl struct {
	username     string
	passwordHash string
	sessions     map[string]time.Time
	mutex        sync.RWMutex
}

func NewAuthManager() (AuthManager, error) {
	err := godotenv.Load("server.env")
	if err != nil {
		return nil, fmt.Errorf("failed to load server.env: %w", err)
	}

	username := os.Getenv("SERVER_USERNAME")
	password := os.Getenv("SERVER_PASSWORD")

	if username == "" || password == "" {
		return nil, fmt.Errorf("SERVER_USERNAME and SERVER_PASSWORD must be set in server.env")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	return &AuthManagerImpl{
		username:     username,
		passwordHash: string(passwordHash),
		sessions:     make(map[string]time.Time),
	}, nil
}

func (am *AuthManagerImpl) Authenticate(username, password string) (string, error) {
	if username != am.username {
		return "", fmt.Errorf("invalid username")
	}

	err := bcrypt.CompareHashAndPassword([]byte(am.passwordHash), []byte(password))
	if err != nil {
		return "", fmt.Errorf("invalid password")
	}

	token, err := am.generateToken()
	if err != nil {
		return "", fmt.Errorf("failed to generate session token: %w", err)
	}

	am.mutex.Lock()
	am.sessions[token] = time.Now().Add(24 * time.Hour)
	am.mutex.Unlock()

	return token, nil
}

func (am *AuthManagerImpl) ValidateSession(token string) bool {
	am.mutex.RLock()
	expiry, exists := am.sessions[token]
	am.mutex.RUnlock()

	if !exists {
		return false
	}

	if time.Now().After(expiry) {
		am.mutex.Lock()
		delete(am.sessions, token)
		am.mutex.Unlock()
		return false
	}

	return true
}

func (am *AuthManagerImpl) generateToken() (string, error) {
	bytes := make([]byte, 32)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}

	return base64.URLEncoding.EncodeToString(bytes), nil
}
