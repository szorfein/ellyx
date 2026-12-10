package zip

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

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
	workdir      = "/media/ellyx-portal"
	//workdir = "/tmp/ellyx"
)

// EncryptFile encrypts a file (like a .zip) using Argon2id and AES-256-GCM
// func encryptFile(inputPath, outputPath, password string) error {
func encryptFile(inputPath string, outputPath string, password []byte) error {
	if len(password) == 0 {
		return fmt.Errorf("password must not be empty")
	}
	if err := rejectSamePath(inputPath, outputPath); err != nil {
		return err
	}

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
	defer clear(key)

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

	// 6. Write the Salt, Nonce, and Ciphertext atomically with owner-only permissions
	payload := make([]byte, 0, saltSize+nonceSize+len(ciphertext))
	payload = append(payload, salt...)
	payload = append(payload, nonce...)
	payload = append(payload, ciphertext...)
	clear(salt)
	clear(nonce)
	clear(plaintext)
	clear(ciphertext)

	if err := writeFileAtomic(outputPath, payload, 0o600); err != nil {
		return fmt.Errorf("failed to write encrypted file: %w", err)
	}
	clear(payload)
	return nil
}

func Encrypt(srcArchive string, userID string, password []byte) error {
	zipFile := srcArchive
	encFile := filepath.Base(srcArchive) + ".enc"
	if err := validateUserID(userID); err != nil {
		return err
	}
	destDir := filepath.Join(workdir, userID)
	destFullPath := filepath.Join(destDir, encFile)

	if err := os.MkdirAll(destDir, 0o700); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}
	if err := os.Chmod(destDir, 0o700); err != nil {
		return fmt.Errorf("failed to secure destination directory: %w", err)
	}

	fmt.Println("Encrypting ZIP file...")
	err := encryptFile(zipFile, destFullPath, password)
	if err != nil {
		return fmt.Errorf("encryption failed: %v", err)
	}

	fmt.Println("Encryption successful! Saved to:", destFullPath)
	return nil
}

func validateUserID(userID string) error {
	if userID == "" {
		return fmt.Errorf("user ID must not be empty")
	}
	if userID == "." || userID == ".." {
		return fmt.Errorf("invalid user ID")
	}
	if strings.ContainsAny(userID, `/\`) || strings.ContainsRune(userID, 0) {
		return fmt.Errorf("invalid user ID")
	}
	return nil
}

func rejectSamePath(inputPath, outputPath string) error {
	inputAbs, err := filepath.Abs(inputPath)
	if err != nil {
		return fmt.Errorf("failed to resolve input path: %w", err)
	}
	outputAbs, err := filepath.Abs(outputPath)
	if err != nil {
		return fmt.Errorf("failed to resolve output path: %w", err)
	}
	if filepath.Clean(inputAbs) == filepath.Clean(outputAbs) {
		return fmt.Errorf("input and output paths must be different")
	}
	return nil
}

func writeFileAtomic(outputPath string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(dir, ".ellyx-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()

	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpPath, outputPath)
}
