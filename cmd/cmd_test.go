package cmd

import (
	"strings"
	"testing"

	"github.com/omidnikrah/go-tidis/storage"
)

func TestExecuteCommand_SetAndGet(t *testing.T) {
	storage := storage.NewStorage()
	authManager := &mockAuthManager{}
	
	ctx := &CommandContext{
		Storage:      storage,
		AuthManager:  authManager,
		Authenticated: true,
	}
	
	// Test SET command
	result := ExecuteCommand(ctx, []string{"SET", "key1", "value1"})
	if result != "OK" {
		t.Errorf("Expected OK, got %s", result)
	}
	
	// Test GET command
	result = ExecuteCommand(ctx, []string{"GET", "key1"})
	if result != "value1" {
		t.Errorf("Expected value1, got %s", result)
	}
}

func TestExecuteCommand_Delete(t *testing.T) {
	storage := storage.NewStorage()
	authManager := &mockAuthManager{}
	
	ctx := &CommandContext{
		Storage:      storage,
		AuthManager:  authManager,
		Authenticated: true,
	}
	
	// Set a key first
	ExecuteCommand(ctx, []string{"SET", "key1", "value1"})
	
	// Test DELETE command
	result := ExecuteCommand(ctx, []string{"DELETE", "key1"})
	if result != "1" {
		t.Errorf("Expected 1, got %s", result)
	}
	
	// Verify deletion
	result = ExecuteCommand(ctx, []string{"GET", "key1"})
	if result != "(nil)" {
		t.Errorf("Expected (nil), got %s", result)
	}
}

func TestExecuteCommand_Exists(t *testing.T) {
	storage := storage.NewStorage()
	authManager := &mockAuthManager{}
	
	ctx := &CommandContext{
		Storage:      storage,
		AuthManager:  authManager,
		Authenticated: true,
	}
	
	// Set a key
	ExecuteCommand(ctx, []string{"SET", "key1", "value1"})
	
	// Test EXISTS command
	result := ExecuteCommand(ctx, []string{"EXISTS", "key1"})
	if result != "1" {
		t.Errorf("Expected 1, got %s", result)
	}
	
	// Test non-existent key
	result = ExecuteCommand(ctx, []string{"EXISTS", "nonexistent"})
	if result != "0" {
		t.Errorf("Expected 0, got %s", result)
	}
}

func TestExecuteCommand_Keys(t *testing.T) {
	storage := storage.NewStorage()
	authManager := &mockAuthManager{}
	
	ctx := &CommandContext{
		Storage:      storage,
		AuthManager:  authManager,
		Authenticated: true,
	}
	
	// Set some keys
	ExecuteCommand(ctx, []string{"SET", "key1", "value1"})
	ExecuteCommand(ctx, []string{"SET", "key2", "value2"})
	
	// Test KEYS command
	result := ExecuteCommand(ctx, []string{"KEYS", "*"})
	if result == "(empty list or set)" {
		t.Error("Expected some keys to be returned")
	}
}

func TestExecuteCommand_TTL(t *testing.T) {
	storage := storage.NewStorage()
	authManager := &mockAuthManager{}
	
	ctx := &CommandContext{
		Storage:      storage,
		AuthManager:  authManager,
		Authenticated: true,
	}
	
	// Set a key with expiration
	ExecuteCommand(ctx, []string{"SET", "expiring", "value", "EX", "10"})
	
	// Test TTL command
	result := ExecuteCommand(ctx, []string{"TTL", "expiring"})
	ttl := result
	if ttl == "-2" || ttl == "-1" {
		t.Errorf("Expected positive TTL, got %s", ttl)
	}
}

func TestExecuteCommand_Ping(t *testing.T) {
	storage := storage.NewStorage()
	authManager := &mockAuthManager{}
	
	ctx := &CommandContext{
		Storage:      storage,
		AuthManager:  authManager,
		Authenticated: false, // PING doesn't require auth
	}
	
	// Test PING command
	result := ExecuteCommand(ctx, []string{"PING"})
	if result != "PONG" {
		t.Errorf("Expected PONG, got %s", result)
	}
}

func TestExecuteCommand_Authentication(t *testing.T) {
	storage := storage.NewStorage()
	authManager := &mockAuthManager{}
	
	ctx := &CommandContext{
		Storage:      storage,
		AuthManager:  authManager,
		Authenticated: false,
	}
	
	// Test that protected commands require authentication
	result := ExecuteCommand(ctx, []string{"GET", "key1"})
	if !strings.Contains(result, "Authentication required") {
		t.Errorf("Expected authentication error, got %s", result)
	}
}

func TestExecuteCommand_InvalidCommand(t *testing.T) {
	storage := storage.NewStorage()
	authManager := &mockAuthManager{}
	
	ctx := &CommandContext{
		Storage:      storage,
		AuthManager:  authManager,
		Authenticated: true,
	}
	
	// Test invalid command
	result := ExecuteCommand(ctx, []string{"INVALID"})
	if !strings.Contains(result, "Unknown command") {
		t.Errorf("Expected unknown command error, got %s", result)
	}
}

func TestExecuteCommand_EmptyCommand(t *testing.T) {
	storage := storage.NewStorage()
	authManager := &mockAuthManager{}
	
	ctx := &CommandContext{
		Storage:      storage,
		AuthManager:  authManager,
		Authenticated: true,
	}
	
	// Test empty command
	result := ExecuteCommand(ctx, []string{})
	if !strings.Contains(result, "Empty command") {
		t.Errorf("Expected empty command error, got %s", result)
	}
}

// Mock auth manager for testing
type mockAuthManager struct{}

func (m *mockAuthManager) Authenticate(username, password string) (string, error) {
	return "mock-token", nil
}

func (m *mockAuthManager) ValidateSession(token string) bool {
	return true
}

