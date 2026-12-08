// Package gpg
// This part export all the GPG keys from the main key
package gpg

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"ellyx/internal/zip"

	"golang.org/x/term"
)

func exportPublicKey(keyID, outputPath string) error {
	fmt.Println("Exporting public key...")
	// 2. Set up the GPG command
	cmd := exec.Command("gpg",
		"--batch",
		"--yes",
		"--pinentry-mode", "loopback",
		"--passphrase-fd", "0",
		"-a",
		"--export",
		keyID,
	)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// 4. Execute
	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("gpg export failed: %v\nStderr: %s", err, stderr.String())
	}

	// 5. Write to file with strict permissions
	err = os.WriteFile(outputPath, stdout.Bytes(), 0o600)
	if err != nil {
		return fmt.Errorf("failed to write key file: %v", err)
	}

	return nil
}

func exportSecretKey(keyID, outputPath string, passBytes []byte) error {
	fmt.Println("Exporting secret key...")
	// 1. Set up the GPG command
	cmd := exec.Command("gpg",
		"--batch",
		"--yes",
		"--pinentry-mode", "loopback",
		"--passphrase-fd", "0",
		"-a",
		"--export-secret-keys",
		keyID,
	)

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

	// 4. Write to file with strict permissions
	err = os.WriteFile(outputPath, stdout.Bytes(), 0o600)
	if err != nil {
		return fmt.Errorf("failed to write key file: %v", err)
	}

	return nil
}

// ExportSecretSubKey is used to create lesser keys
func exportSecretSubKey(keyID, outputPath string, passBytes []byte) error {
	fmt.Println("Exporting secret subkey...")
	// 1. Set up the GPG command
	cmd := exec.Command("gpg",
		"--batch",
		"--yes",
		"--pinentry-mode", "loopback",
		"--passphrase-fd", "0",
		"-a",
		"--export-secret-subkeys",
		keyID,
	)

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

	// 4. Write to file with strict permissions
	err = os.WriteFile(outputPath, stdout.Bytes(), 0o600)
	if err != nil {
		return fmt.Errorf("failed to write key file: %v", err)
	}

	return nil
}

// export secret keys requiring passwords
func expulseSecrets(key GpgKey, secretKey string, secretSubKey string, passBytes []byte) error {
	// ReadPassword hides the input as the user types

	// GPG expects a newline at the end of the passphrase
	passBytes = append(passBytes, '\n')

	err := exportSecretKey(key.UserID, secretKey, passBytes)
	if err != nil {
		return fmt.Errorf("failed: %s", err)
	}

	err = exportSecretSubKey(key.UserID, secretSubKey, passBytes)
	if err != nil {
		return fmt.Errorf("failed: %s", err)
	}

	return nil
}

// keysPath return keys path from a tmpdir
func keysPath(tempDir string) (sec string, pub string, sub string) {
	sec = filepath.Join(tempDir, "myprivatekeys.asc")
	pub = filepath.Join(tempDir, "mypublic.asc")
	sub = filepath.Join(tempDir, "mysecretsub.asc")
	return sec, pub, sub
}

func Expulse(key GpgKey) error {
	keyID := key.KeyID
	if key.IsStub {
		return fmt.Errorf("only master key can be expulsed")
	}

	dirName, err := os.MkdirTemp("", "ellyx")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dirName) }()

	// passBytes, err := term.ReadPassword(int(os.Stdin.Fd()))
	passBytes, err := ReadPasswordMasked("Enter GPG Passphrase: ")
	if err != nil {
		return fmt.Errorf("failed to read password: %v", err)
	}

	// Print a newline because ReadPassword doesn't echo the 'Enter' key press
	fmt.Println()

	// IMPORTANT: Wipe the password from memory when the function exits
	defer func() {
		for i := range passBytes {
			passBytes[i] = 0 // Overwrite with zeros
		}
	}()

	secretKey, publicKey, subKeys := keysPath(dirName)

	err = expulseSecrets(key, secretKey, subKeys, passBytes)
	if err != nil {
		return err
	}

	err = exportPublicKey(keyID, publicKey)
	if err != nil {
		return fmt.Errorf("failed: %s", err)
	}

	fmt.Printf("Successfully exported keys: %s, %s and %s from %s\n", secretKey, publicKey, subKeys, keyID)

	archive, err := zip.Compress("master", dirName, []string{secretKey, subKeys, publicKey})
	if err != nil {
		return err
	}

	err = zip.Encrypt(archive, key.UserID, passBytes)
	if err != nil {
		return err
	}

	// Job on subkeys
	err = Clean(key, passBytes)
	if err != nil {
		return err
	}

	err = Import(key.UserID, subKeys, passBytes)
	if err != nil {
		return err
	}

	err = ExportSubkeys(key, subKeys, passBytes)
	if err != nil {
		return err
	}

	// More easy to clean now, and import via --summon
	// Set a Stub key, GPG can't --delete-secret-keys on a stub key
	key.IsStub = true
	err = Clean(key, passBytes)
	if err != nil {
		return err
	}

	return nil
}

// ReadPasswordMasked reads a password from stdin, printing '*' for each byte.
// The caller should clear the returned bytes when they are no longer needed.
func ReadPasswordMasked(prompt string) (password []byte, err error) {
	if _, err := fmt.Print(prompt); err != nil {
		return nil, err
	}

	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return nil, fmt.Errorf("failed to set raw mode: %w", err)
	}
	defer func() {
		if restoreErr := term.Restore(int(os.Stdin.Fd()), oldState); restoreErr != nil {
			clear(password)
			password = nil
			err = errors.Join(err, fmt.Errorf("failed to restore terminal: %w", restoreErr))
		}
	}()

	return readPasswordMasked(os.Stdin, os.Stdout)
}

func readPasswordMasked(input io.Reader, output io.Writer) (password []byte, err error) {
	defer func() {
		if err != nil {
			clear(password)
			password = nil
		}
	}()
	var buf [1]byte
	defer clear(buf[:])
	for {
		n, readErr := input.Read(buf[:])
		if n == 0 {
			if readErr != nil {
				return password, readErr
			}
			continue
		}
		b := buf[0]

		switch b {
		case '\r', '\n':
			_, err = fmt.Fprintln(output)
			return password, err
		case '\x03':
			_, writeErr := fmt.Fprintln(output)
			return password, errors.Join(fmt.Errorf("interrupted by user"), writeErr)
		case '\x7f', '\b':
			if len(password) > 0 {
				password[len(password)-1] = 0
				password = password[:len(password)-1]
				_, err = fmt.Fprint(output, "\b \b")
			}
		default:
			if len(password) == cap(password) {
				grown := make([]byte, len(password), 2*cap(password)+1)
				copy(grown, password)
				clear(password)
				password = grown
			}
			password = append(password, b)
			_, err = fmt.Fprint(output, "*")
		}
		if err != nil {
			return password, err
		}
		if readErr != nil {
			return password, readErr
		}
	}
}
