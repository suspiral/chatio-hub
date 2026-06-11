package storage

import "testing"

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

	decrypted, err := DecryptSecret(encrypted, key)
	if err != nil {
		t.Fatalf("decrypt failed: %v", err)
	}

	if decrypted != plaintext {
		t.Fatalf("decrypted mismatch: got %q, want %q", decrypted, plaintext)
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
