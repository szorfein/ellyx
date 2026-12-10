// Package gpg
// Each time you import keys, you have to clean the installed key
// gpg --delete-secret-keys alice
// gpg --delete-keys alice
// When deleting key with --batch, the key fingerprint is required
package gpg

import (
	"bytes"
	"fmt"
	"os/exec"
)

func deleteSecretKeys(key GpgKey, passBytes []byte) error {
	if key.IsStub {
		return nil
	}
	fmt.Println(">> Deleting Secret key", key.UserID, key.KeyID)
	cmd := exec.Command("gpg",
		"--batch",
		"--yes",
		"--pinentry-mode", "loopback",
		"--passphrase-fd", "0",
		"--delete-secret-keys",
		key.FingerPrintID,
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
		return fmt.Errorf("gpg delete secrets failed: %v\nStderr: %s", err, stderr.String())
	}

	return nil
}

func deleteKeys(key GpgKey, passBytes []byte) error {
	fmt.Println(">> Deleting key", key.UserID)

	cmd := exec.Command("gpg",
		"--batch",
		"--yes",
		"--pinentry-mode", "loopback",
		"--passphrase-fd", "0",
		"--delete-keys",
		key.FingerPrintID,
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
		return fmt.Errorf("gpg delete failed: %v\nStderr: %s", err, stderr.String())
	}

	return nil
}

func Clean(key GpgKey, passByte []byte) error {
	if !key.IsPresent {
		return nil
	}

	err := deleteSecretKeys(key, passByte)
	if err != nil {
		return err
	}

	err = deleteKeys(key, passByte)
	if err != nil {
		return err
	}

	return nil
}

func OnlyCleanOP(key GpgKey) error {
	if !key.IsPresent {
		return fmt.Errorf("no key available")
	}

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

	err = Clean(key, passBytes)
	if err != nil {
		return err
	}

	return nil
}
