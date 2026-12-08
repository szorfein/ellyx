package zip

import (
	"crypto/aes"
	"crypto/cipher"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"golang.org/x/crypto/argon2"
)

// DecryptFile decrypts a file encrypted by EncryptFile
func DecryptFile(inputPath string, outputPath string, password []byte) error {
	fmt.Println("\nDecrypting ZIP file...")

	if len(password) == 0 {
		return fmt.Errorf("password must not be empty")
	}
	if err := rejectSamePath(inputPath, outputPath); err != nil {
		return err
	}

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
	defer clear(key)

	// 5. Create AES-GCM cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return fmt.Errorf("failed to create cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return fmt.Errorf("failed to create GCM: %w", err)
	}
	if len(ciphertext) < gcm.Overhead() {
		return errors.New("encrypted file is too short or corrupted")
	}

	// 6. Decrypt and verify authenticity
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		// If this fails, it means either the password is wrong, or the file was tampered with
		return errors.New("decryption failed: wrong password or corrupted file")
	}

	// 7. Write the decrypted ZIP file to disk
	if err := writeFileAtomic(outputPath, plaintext, 0o600); err != nil {
		return fmt.Errorf("failed to write decrypted file: %w", err)
	}
	clear(plaintext)
	fmt.Println("Decryption successful! Saved to:", outputPath)
	return nil
}

func FindLastArchive(userID string, search string) (string, error) {
	if err := validateUserID(userID); err != nil {
		return "", err
	}
	// "ellyx@protonmail.com"
	// dirPath := filepath.Join("/media/ellyx/", userID)
	dirPath := filepath.Join(workdir, userID)
	prefix, err := parsePrefix(search)
	if err != nil {
		return "", err
	}

	globPattern := "*" + prefix + "*.zip.enc" // e.g: "*master*.zip.enc"
	// Pattern to match any file containing "master" and ending with ".zip.enc"
	pattern := filepath.Join(dirPath, string(globPattern))

	// Find all matching files in the directory
	files, err := filepath.Glob(pattern)
	if err != nil {
		return "", fmt.Errorf("error searching directory: %v", err)
	}

	if len(files) == 0 {
		return "", fmt.Errorf("no master files found in the directory")
	}

	// Sort the files alphabetically.
	// Because the filenames start with YYYY-MM-DD, this sorts them chronologically.
	sort.Strings(files)

	// The last element in the sorted slice is the most recent one
	lastMasterFile := files[len(files)-1]

	return lastMasterFile, nil
}
