// Package gpg
// Capture the password securely
package gpg

import (
	"errors"
	"fmt"
	"io"
)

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
