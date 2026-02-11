package jwt

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestUserGenerateJWT_ValidToken(t *testing.T) {
	token, err := UserGenerateJWT(1, 100)
	if err != nil {
		t.Fatalf("Failed to generate JWT: %v", err)
	}
	if token == "" {
		t.Fatal("Generated token is empty")
	}
}

func TestUserParseJWT_ValidToken(t *testing.T) {
	userID := int64(42)
	eid := int64(100)

	token, err := UserGenerateJWT(userID, eid)
	if err != nil {
		t.Fatalf("Failed to generate JWT: %v", err)
	}

	parsedUserID, parsedEid, err := UserParseJWT(token)
	if err != nil {
		t.Fatalf("Failed to parse JWT: %v", err)
	}

	if parsedUserID != userID {
		t.Errorf("Expected user_id %d, got %d", userID, parsedUserID)
	}
	if parsedEid != eid {
		t.Errorf("Expected eid %d, got %d", eid, parsedEid)
	}
}

func TestUserParseJWT_InvalidToken(t *testing.T) {
	_, _, err := UserParseJWT("invalid.token.string")
	if err == nil {
		t.Error("Expected error for invalid token, got nil")
	}
}

func TestUserParseJWT_ExpiredToken(t *testing.T) {
	// Create a token that is already expired
	claims := jwt.MapClaims{
		"user_id": float64(1),
		"eid":     float64(1),
		"exp":     time.Now().Add(-1 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(secretKey)
	if err != nil {
		t.Fatalf("Failed to create expired token: %v", err)
	}

	_, _, err = UserParseJWT(tokenString)
	if err == nil {
		t.Error("Expected error for expired token, got nil")
	}
}

func TestUserParseJWT_MissingEid(t *testing.T) {
	// Create a token without eid claim (simulating a SaaS user token)
	claims := jwt.MapClaims{
		"user_id": float64(1),
		"exp":     time.Now().Add(1 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(secretKey)
	if err != nil {
		t.Fatalf("Failed to create token without eid: %v", err)
	}

	_, _, err = UserParseJWT(tokenString)
	if err == nil {
		t.Error("Expected error for token without eid, got nil")
	}
}

func TestUserGenerateJWT_DifferentUsers(t *testing.T) {
	token1, _ := UserGenerateJWT(1, 100)
	token2, _ := UserGenerateJWT(2, 100)

	if token1 == token2 {
		t.Error("Different users should generate different tokens")
	}
}
