package auth

import (
	"testing"
	"time"
)

func TestJWTCreateAndParse(t *testing.T) {
	manager := NewManager("secret", "issuer", time.Hour)
	token, err := manager.Create("user-1", "demo@example.com", "lab")
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	claims, err := manager.Parse(token)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if claims.UserID != "user-1" || claims.Email != "demo@example.com" || claims.Role != "lab" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}
