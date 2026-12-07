package zip

import (
	"crypto/aes"
	"crypto/cipher"
	"errors"
	"fmt"
	"os"

	"golang.org/x/crypto/argon2"
)

// DecryptFile decrypts a file encrypted by EncryptFile
func DecryptFile(inputPath string, outputPath string, password []byte) error {
	fmt.Println("\nDecrypting ZIP file...")

	// 1. Read the encrypted file
	data, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("failed to read encrypted file: %w", err)
	}

	// 2. Ensure the file is large enough to contain salt and nonce
	if len(data) < saltSize+nonceSize {
		return errors.New("encrypted file is too short or corrupted")
	}

	// 3. Extract salt, nonce, and ciphertext
	salt := data[:saltSize]
	nonce := data[saltSize : saltSize+nonceSize]
	ciphertext := data[saltSize+nonceSize:]

	// 4. Derive the key using the extracted salt and provided password
	key := argon2.IDKey(password, salt, argonTime, argonMemory, argonThreads, keySize)

	// 5. Create AES-GCM cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return fmt.Errorf("failed to create cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return fmt.Errorf("failed to create GCM: %w", err)
	}

	// 6. Decrypt and verify authenticity
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		// If this fails, it means either the password is wrong, or the file was tampered with
		return errors.New("decryption failed: wrong password or corrupted file")
	}

	fmt.Println("Decryption successful! Saved to:", outputPath)

	// 7. Write the decrypted ZIP file to disk
	return os.WriteFile(outputPath, plaintext, 0o644)
}
