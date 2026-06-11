package storage

import (
	"strings"
	"testing"
)

func TestEncryptDecrypt(t *testing.T) {
	key := "12345678901234567890123456789012" // exactly 32 bytes
	plaintext := "sk-ant-api03-secret-key-123456"

	encrypted, err := EncryptSecret(plaintext, key)
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}

	if encrypted == plaintext {
		t.Fatal("encrypted should not equal plaintext")
	}

	if !strings.HasPrefix(encrypted, "enc:v1:") {
		t.Fatalf("encrypted should have enc:v1: prefix, got: %s", encrypted)
	}

	decrypted, err := DecryptSecret(encrypted, key)
	if err != nil {
		t.Fatalf("decrypt failed: %v", err)
	}

	if decrypted != plaintext {
		t.Fatalf("decrypted mismatch: got %q, want %q", decrypted, plaintext)
	}
}

func TestDecryptLegacyPlaintext(t *testing.T) {
	key := "12345678901234567890123456789012"
	legacy := "plaintext-api-key-without-prefix"

	// Should return as-is for backward compatibility
	decrypted, err := DecryptSecret(legacy, key)
	if err != nil {
		t.Fatalf("decrypt legacy failed: %v", err)
	}

	if decrypted != legacy {
		t.Fatalf("legacy plaintext should return as-is, got %q", decrypted)
	}
}

func TestEncryptEmptyString(t *testing.T) {
	key := "12345678901234567890123456789012"
	encrypted, err := EncryptSecret("", key)
	if err != nil {
		t.Fatalf("encrypt empty failed: %v", err)
	}
	if encrypted != "" {
		t.Fatal("empty string should encrypt to empty")
	}
}
