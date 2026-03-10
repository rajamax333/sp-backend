package services

import (
	"testing"
)

// TestLoginValidation tests the login validation logic
func TestLoginValidation(t *testing.T) {
	authService := NewAuthService()

	// Test empty email
	_, err := authService.Login("", "password123")
	if err == nil {
		t.Error("Expected error for empty email, got nil")
	}
	if err.Error() != "email is required" {
		t.Errorf("Expected 'email is required', got '%s'", err.Error())
	}

	// Test empty password
	_, err = authService.Login("test@example.com", "")
	if err == nil {
		t.Error("Expected error for empty password, got nil")
	}
	if err.Error() != "password is required" {
		t.Errorf("Expected 'password is required', got '%s'", err.Error())
	}

	// Test whitespace-only email
	_, err = authService.Login("   ", "password123")
	if err == nil {
		t.Error("Expected error for whitespace-only email, got nil")
	}

	// Test whitespace-only password
	_, err = authService.Login("test@example.com", "   ")
	if err == nil {
		t.Error("Expected error for whitespace-only password, got nil")
	}
}

