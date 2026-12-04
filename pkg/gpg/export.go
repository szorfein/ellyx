package gpg

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"

	"golang.org/x/term"
)

func exportPublicKey(keyID, outputPath string) error {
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

func exportSecretKey(keyID, outputPath string) error {
	// 1. Securely prompt for the password

	// ReadPassword hides the input as the user types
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

	// GPG expects a newline at the end of the passphrase
	passBytes = append(passBytes, '\n')

	// 2. Set up the GPG command
	cmd := exec.Command("gpg",
		"--batch",
		"--yes",
		"--pinentry-mode", "loopback",
		"--passphrase-fd", "0",
		"-a",
		"--export-secret-keys",
		keyID,
	)

	// 3. Pass the passphrase securely via stdin using bytes.NewReader
	// (Using bytes.NewReader avoids converting the []byte to a string,
	// keeping it entirely in the wipeable byte slice!)
	cmd.Stdin = bytes.NewReader(passBytes)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// 4. Execute
	err = cmd.Run()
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

func Expulse(key GpgKey) error {
	keyID := key.KeyID
	secretKeyFile := "/tmp/myprivatekeys.asc"
	publicKeyFile := "/tmp/mypublic.asc"

	fmt.Println("Exporting secret key...")
	err := exportSecretKey(keyID, secretKeyFile)
	if err != nil {
		return fmt.Errorf("failed: %s", err)
	}

	fmt.Println("Exporting public key...")
	err = exportPublicKey(keyID, publicKeyFile)
	if err != nil {
		return fmt.Errorf("failed: %s", err)
	}

	fmt.Printf("Successfully exported secret key to %s\n", secretKeyFile)
	return nil
}

// ReadPasswordMasked reads a password from stdin, printing '*' for each character.
// It returns a []byte to allow for secure memory wiping.
func ReadPasswordMasked(prompt string) ([]byte, error) {
	fmt.Print(prompt)

	// 1. Put the terminal in raw mode (disables default line buffering and echo)
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return nil, fmt.Errorf("failed to set raw mode: %v", err)
	}
	// 2. Ensure we restore the terminal state when the function exits
	defer func() { _ = term.Restore(int(os.Stdin.Fd()), oldState) }()

	var password []byte
	buf := make([]byte, 1)

	for {
		// Read exactly one byte at a time
		n, err := os.Stdin.Read(buf)
		if err != nil {
			return nil, err
		}
		if n == 0 {
			continue
		}

		b := buf[0]

		switch b {
		case '\r', '\n': // Enter key
			fmt.Println() // Print a newline since raw mode doesn't echo it
			return password, nil
		case '\x03': // Ctrl+C
			fmt.Println()
			return nil, fmt.Errorf("interrupted by user")
		case '\x7f', '\b': // Backspace (DEL or BS)
			if len(password) > 0 {
				password = password[:len(password)-1] // Remove last byte
				// Terminal trick: move cursor back, print space (erases '*'), move back again
				fmt.Print("\b \b")
			}
		default: // Any other printable character
			password = append(password, b)
			fmt.Print("*") // Mask the character
		}
	}
}
