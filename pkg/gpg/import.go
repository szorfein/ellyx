// This part import keys from .zip.enc
package gpg

import (
	"bytes"
	"fmt"
	"os/exec"
)

// Import use gpg --import
func Import(key GpgKey, keyPath string, passBytes []byte) error {
	fmt.Printf("Importing key: %s...\n", key.UserID)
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
