package auth

import "testing"

func TestGenerateAndValidateToken(t *testing.T) {
	secret := "mysecretkey"

	token, err := GenerateToken("testuser", secret)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	claims, err := ValidateToken(token, secret)
	if err != nil {
		t.Fatalf("Failed to validate token: %v", err)
	}

	if claims.Username != "testuser" {
		t.Errorf("Expected username 'testuser', got '%s'", claims.Username)
	}
}

func TestValidateTToken_WrongSecret(t *testing.T) {
	token, _ := GenerateToken("testuser", "mysecretkey")

	_, err := ValidateToken(token, "wrongsecret")
	if err == nil {
		t.Error("Expected error for wrong secret, got nil")
	}
}