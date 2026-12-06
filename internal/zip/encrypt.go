package zip

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/crypto/argon2"
)

// Cryptographic constants
// Better use with Example: 128 MB memory, 3 iterations, 4 threads
// key := argon2.IDKey([]byte(password), salt, 3, 128*1024, 4, 32)
// max memory = 256 * 1024
const (
	saltSize  = 16 // 16 bytes salt
	nonceSize = 12 // 12 bytes nonce for AES-GCM
	keySize   = 32 // 32 bytes (256 bits) for AES-256

	// Argon2id parameters (Tune these based on your server's hardware)
	// argonTime    = 1         // Number of iterations
	argonTime = 4 // Number of iterations
	//argonMemory  = 64 * 1024 // 64 MB memory cost
	argonMemory  = 256 * 1024 // 64 MB memory cost
	argonThreads = 4          // Degree of parallelism
)

// EncryptFile encrypts a file (like a .zip) using Argon2id and AES-256-GCM
// func encryptFile(inputPath, outputPath, password string) error {
func encryptFile(inputPath string, outputPath string, password []byte) error {
	// 1. Read the plaintext file (the ZIP archive)
	plaintext, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("failed to read input file: %w", err)
	}

	// 2. Generate random salt and nonce
	salt := make([]byte, saltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return fmt.Errorf("failed to generate salt: %w", err)
	}

	nonce := make([]byte, nonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return fmt.Errorf("failed to generate nonce: %w", err)
	}

	// 3. Derive the AES-256 key using Argon2id
	// key := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, keySize)
	key := argon2.IDKey(password, salt, argonTime, argonMemory, argonThreads, keySize)

	// 4. Create AES-GCM cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return fmt.Errorf("failed to create cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return fmt.Errorf("failed to create GCM: %w", err)
	}

	// 5. Encrypt the data
	// gcm.Seal appends the encrypted data and the authentication tag to the dst slice
	ciphertext := gcm.Seal(nil, nonce, plaintext, nil)

	// 6. Write the Salt, Nonce, and Ciphertext to the output file
	outFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer func() { _ = outFile.Close() }()

	if _, err := outFile.Write(salt); err != nil {
		return err
	}
	if _, err := outFile.Write(nonce); err != nil {
		return err
	}
	if _, err := outFile.Write(ciphertext); err != nil {
		return err
	}

	return nil
}

func Encrypt(srcArchive string, password []byte) error {
	// Example usage:
	zipFile := srcArchive
	encFile := filepath.Base(srcArchive) + ".enc"
	//password := "SuperSecretPassword123!"

	// Note: For this example to run, ensure "archive.zip" exists in your directory.
	// If it doesn't, you can create a dummy file for testing:
	// os.WriteFile(zipFile, []byte("This is a dummy zip file content for testing."), 0644)

	fmt.Println("Encrypting ZIP file...")
	err := encryptFile(zipFile, encFile, password)
	if err != nil {
		return fmt.Errorf("encryption failed: %v", err)
	}
	fmt.Println("Encryption successful! Saved to:", encFile)
	return nil
}
