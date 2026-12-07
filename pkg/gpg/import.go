// This part import keys from .zip.enc
package gpg

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"

	"ellyx/internal/zip"
)

// Import use gpg --import
func Import(userID string, keyPath string, passBytes []byte) error {
	fmt.Printf("Importing key: %s...\n", userID)
	// 1. Set up the GPG command
	cmd := exec.Command("gpg",
		"--batch",
		"--yes",
		"--pinentry-mode", "loopback",
		"--passphrase-fd", "0",
		"-a",
		"--import",
		keyPath,
	)

	// GPG expects a newline at the end of the passphrase
	passBytes = append(passBytes, '\n')

	// 2. Pass the passphrase securely via stdin using bytes.NewReader
	// (Using bytes.NewReader avoids converting the []byte to a string,
	// keeping it entirely in the wipeable byte slice!)
	cmd.Stdin = bytes.NewReader(passBytes)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// 3. Execute
	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("gpg export failed: %v\nStderr: %s", err, stderr.String())
	}

	return nil
}

func FindLastMaster(userID string) (string, error) {
	// "ellyx@protonmail.com"
	// dirPath := filepath.Join("/media/ellyx/", userID)
	dirPath := filepath.Join("/home/user/mylabs/ellyx/", userID)

	// Pattern to match any file containing "master" and ending with ".zip.enc"
	pattern := filepath.Join(dirPath, "*master*.zip.enc")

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

func ImportLastMaster(userID string, lastMasterPath string) error {
	decFile := "archive_decrypted.zip"
	password, err := ReadPasswordMasked("Enter GPG Passphrase: ")
	if err != nil {
		return fmt.Errorf("failed to read password: %v", err)
	}

	// Print a newline because ReadPassword doesn't echo the 'Enter' key press
	fmt.Println()

	// IMPORTANT: Wipe the password from memory when the function exits
	defer func() {
		for i := range password {
			password[i] = 0 // Overwrite with zeros
		}
	}()

	tempDir, err := os.MkdirTemp("", "ellyx")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tempDir) }()

	decryptTo := filepath.Join(tempDir, decFile)

	err = zip.DecryptFile(lastMasterPath, decryptTo, password)
	if err != nil {
		return fmt.Errorf("decryption failed: %v", err)
	}

	// zipFilePath := decryptTo // extractToDir := tempDir
	err = zip.Unzip(decryptTo, tempDir)
	if err != nil {
		return fmt.Errorf("error unzipping: %v", err)
	}

	// Importing keys
	secretKey, publicKey, _ := keysPath(tempDir)
	err = Import(userID, secretKey, password)
	if err != nil {
		return err
	}

	err = Import(userID, publicKey, password)
	if err != nil {
		return err
	}

	return nil
}
