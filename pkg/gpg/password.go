// Package gpg
// Capture the password securely
package gpg

import (
	"errors"
	"fmt"
	"io"
	"os"

	"golang.org/x/term"
)

// ReadPasswordMasked reads a password from stdin, printing '*' for each byte.
// The caller should clear the returned bytes when they are no longer needed.
func ReadPasswordMasked(prompt string) (password []byte, err error) {
	if _, err := fmt.Print(prompt); err != nil {
		return nil, err
	}

	// Put the terminal in raw mode (disables default line buffering and echo)
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return nil, fmt.Errorf("failed to set raw mode: %w", err)
	}
	// Ensure we restore the terminal state when the function exits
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
		// Read exactly one byte at a time
		n, readErr := input.Read(buf[:])
		if n == 0 {
			if readErr != nil {
				return password, readErr
			}
			continue
		}
		b := buf[0]

		switch b {
		case '\r', '\n': // Enter key
			_, err = fmt.Fprintln(output)
			return password, err
		case '\x03': // Ctrl+C
			_, writeErr := fmt.Fprintln(output)
			return password, errors.Join(fmt.Errorf("interrupted by user"), writeErr)
		case '\x7f', '\b': // Backspace (DEL or BS)
			if len(password) > 0 {
				password[len(password)-1] = 0
				password = password[:len(password)-1]
				// Terminal trick: move cursor back, print space (erases '*'), move back again
				_, err = fmt.Fprint(output, "\b \b")
			}
		default: // Any other printable character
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
