package gpg

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

func TestReadPasswordMaskedInput(t *testing.T) {
	tests := []struct {
		name, input, password, output string
	}{
		{"carriage return", "s3cr3t\r", "s3cr3t", "******\n"},
		{"line feed", "hello\n", "hello", "*****\n"},
		{"backspaces", "\x7fabc\x7f\bZ\n", "aZ", "***\b \b\b \b*\n"},
		{"empty", "\n", "", "\n"},
		{"multibyte preserved", "é\n", "é", "**\n"},
		{"buffer growth", strings.Repeat("x", 128) + "\n", strings.Repeat("x", 128), strings.Repeat("*", 128) + "\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer
			password, err := readPasswordMasked(strings.NewReader(tt.input), &output)
			if err != nil {
				t.Fatal(err)
			}
			defer clear(password)
			if string(password) != tt.password || output.String() != tt.output {
				t.Fatalf("password = %q, output = %q", password, output.String())
			}
			for _, b := range password[len(password):cap(password)] {
				if b != 0 {
					t.Fatal("deleted password bytes remain in the returned buffer")
				}
			}
		})
	}
}

func TestReadPasswordMaskedRejectsNonTerminal(t *testing.T) {
	input, err := os.CreateTemp(t.TempDir(), "input")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = input.Close() }()
	if _, err := input.WriteString("secret\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := input.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	output, err := os.CreateTemp(t.TempDir(), "output")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = output.Close() }()
	stdin, stdout := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = input, output
	defer func() { os.Stdin, os.Stdout = stdin, stdout }()

	password, err := ReadPasswordMasked("Password: ")
	if err == nil || password != nil {
		t.Fatalf("non-terminal input: password %q, error %v", password, err)
	}
	offset, err := input.Seek(0, io.SeekCurrent)
	if err != nil || offset != 0 {
		t.Fatalf("input was read before raw mode: offset %d, error %v", offset, err)
	}
}

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

func TestReadPasswordMaskedFailures(t *testing.T) {
	writeErr := errors.New("output failed")
	tests := []struct {
		name  string
		input string
		out   io.Writer
		want  error
	}{
		{"EOF after partial password", "secret", io.Discard, io.EOF},
		{"output failure", "secret\n", failingWriter{writeErr}, writeErr},
		{"interrupt", "secret\x03", io.Discard, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			password, err := readPasswordMasked(strings.NewReader(tt.input), tt.out)
			if err == nil || (tt.want != nil && !errors.Is(err, tt.want)) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
			if password != nil {
				t.Fatal("partial password returned on error")
			}
		})
	}
}
