package crypto

import (
	"testing"
)

func TestEncryptDecrypt(t *testing.T) {
	crypto, err := New("test-key-12345")
	if err != nil {
		t.Fatalf("Failed to create crypto: %v", err)
	}

	plaintext := []byte("Hello, World!")
	
	// Encrypt
	ciphertext, err := crypto.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Failed to encrypt: %v", err)
	}

	if len(ciphertext) == 0 {
		t.Fatal("Ciphertext is empty")
	}

	// Decrypt
	decrypted, err := crypto.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("Failed to decrypt: %v", err)
	}

	if string(decrypted) != string(plaintext) {
		t.Errorf("Decrypted text doesn't match. Expected: %s, Got: %s", plaintext, decrypted)
	}
}

func TestEncryptDecryptString(t *testing.T) {
	crypto, err := New("test-key-12345")
	if err != nil {
		t.Fatalf("Failed to create crypto: %v", err)
	}

	plaintext := "Hello, World!"
	
	// Encrypt
	ciphertext, err := crypto.EncryptString(plaintext)
	if err != nil {
		t.Fatalf("Failed to encrypt: %v", err)
	}

	// Decrypt
	decrypted, err := crypto.DecryptString(ciphertext)
	if err != nil {
		t.Fatalf("Failed to decrypt: %v", err)
	}

	if decrypted != plaintext {
		t.Errorf("Decrypted text doesn't match. Expected: %s, Got: %s", plaintext, decrypted)
	}
}

func TestEmptyKey(t *testing.T) {
	_, err := New("")
	if err == nil {
		t.Fatal("Expected error for empty key")
	}
}

