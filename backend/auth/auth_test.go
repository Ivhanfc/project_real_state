package auth

import "testing"

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("secret123")
	if err != nil {
		t.Fatalf("unexpected error hashing password: %v", err)
	}
	if !VerifyPassword("secret123", hash) {
		t.Fatal("expected VerifyPassword to succeed for matching password")
	}
	if VerifyPassword("wrongpass", hash) {
		t.Fatal("expected VerifyPassword to fail for wrong password")
	}
}

func TestGenerateAndParseToken(t *testing.T) {
	token, err := GenerateToken(101, "agente@kairostate.com", "agent")
	if err != nil {
		t.Fatalf("unexpected error generating token: %v", err)
	}

	claims, err := ParseToken(token)
	if err != nil {
		t.Fatalf("unexpected error parsing token: %v", err)
	}
	if claims.UserID != 101 || claims.Email != "agente@kairostate.com" || claims.Role != "agent" {
		t.Fatalf("unexpected claims: %+v", claims)
	}

	if _, err := ParseToken(token + "tampered"); err == nil {
		t.Fatal("expected tampered token to be rejected")
	}
}
