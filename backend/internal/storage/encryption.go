package storage

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"strings"
)

// EncryptSecret encrypts a secret using AES-256-GCM with the given key.
// Returns "enc:v1:<base64>" format for versioning.
func EncryptSecret(plaintext, key string) (string, error) {
	if plaintext == "" {
		return "", nil
	}

	keyBytes := []byte(key)
	if len(keyBytes) != 32 {
		return "", fmt.Errorf("encryption key must be 32 bytes")
	}

	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	encoded := base64.StdEncoding.EncodeToString(ciphertext)
	return "enc:v1:" + encoded, nil
}

// DecryptSecret decrypts a secret encrypted with EncryptSecret.
// Supports "enc:v1:<base64>" format and legacy plaintext fallback.
func DecryptSecret(ciphertext, key string) (string, error) {
	if ciphertext == "" {
		return "", nil
	}

	// Version prefix for future compatibility
	if !strings.HasPrefix(ciphertext, "enc:v1:") {
		// Legacy plaintext - already in database before encryption
		return ciphertext, nil
	}

	// Remove prefix and decode
	encoded := strings.TrimPrefix(ciphertext, "enc:v1:")

	keyBytes := []byte(key)
	if len(keyBytes) != 32 {
		return "", fmt.Errorf("encryption key must be 32 bytes")
	}

	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertextBytes := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertextBytes, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}
