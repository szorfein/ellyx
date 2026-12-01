package gpg

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Would return false if no key <recipient> are found
func Check(recipient string) (bool, error) {
	// Create the command
	cmd := exec.Command("gpg", "-K", "--with-colons", recipient)

	// Create buffers to capture stdout and stderr
	var stdout, stderr bytes.Buffer

	// Assign the buffers to the command
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// Run the command
	err := cmd.Run()
	if err != nil {
		// gpg return 2 when no key are found
		if strings.HasSuffix(err.Error(), "2") {
			return false, nil
		}
		return false, fmt.Errorf("command failed: %v | Stderr: %s", err, stderr.String())
	}

	// Convert buffers to strings
	outStr := stdout.String()

	lines := strings.Split(outStr, "\n")

	// About field returned:
	// https://github.com/CSNW/gnupg/blob/master/doc/DETAILS#description-of-the-fields
	for _, line := range lines {
		if strings.HasPrefix(line, "sec:") {
			fields := strings.Split(line, ":")
			// The Key ID is always the 5th field (index 4)
			if len(fields) > 14 {
				keyID := fields[4]
				stub := fields[14]
				fmt.Printf("Successfully captured Key ID: %s\n", keyID)
				if stub == "#" {
					fmt.Println("-> This is a STUB key (stored on a smartcard/YubiKey).")
				}
			}
		}
		if strings.HasPrefix(line, "uid:") {
			fields := strings.Split(line, ":")
			if len(fields) > 9 {
				userID := fields[9]
				fmt.Println("key name", userID)
				_, after, found := strings.Cut(userID, "<")
				if found {
					// "after" is now "szorfein@protonmail.com>"
					// Trim the trailing ">"
					email := strings.TrimRight(after, ">")
					fmt.Println("Use the email:", email, ", use this ID later when you summon it")
				} else {
					// Fallback if there are no angle brackets (e.g., just "John Doe")
					fmt.Println("fallback to:", userID, ", use this ID later when you summon it")
				}
			}
		}
	}
	return true, nil
}
