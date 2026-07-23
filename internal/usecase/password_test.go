package usecase

import "testing"

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("SecretPass1")
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword(hash, "SecretPass1") {
		t.Fatal("expected password to verify")
	}
	if VerifyPassword(hash, "wrong-password") {
		t.Fatal("expected wrong password to fail")
	}
}

func TestHashPasswordTooShort(t *testing.T) {
	_, err := HashPassword("short")
	if err == nil {
		t.Fatal("expected error for short password")
	}
}
