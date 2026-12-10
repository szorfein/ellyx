package zip

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEncryptFileRoundTrip(t *testing.T) {
	dir := t.TempDir()
	plaintext := []byte("private zip archive contents")
	inputPath := filepath.Join(dir, "archive.zip")
	encryptedPath := filepath.Join(dir, "archive.zip.enc")
	decryptedPath := filepath.Join(dir, "restored.zip")

	if err := os.WriteFile(inputPath, plaintext, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(encryptedPath, []byte("existing"), 0o666); err != nil {
		t.Fatal(err)
	}

	password := []byte("correct horse battery staple")
	if err := encryptFile(inputPath, encryptedPath, password); err != nil {
		t.Fatalf("encryptFile() error = %v", err)
	}

	encrypted, err := os.ReadFile(encryptedPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(encrypted) < saltSize+nonceSize+16 {
		t.Fatalf("encrypted data is too short: %d bytes", len(encrypted))
	}
	if bytes.Equal(encrypted[saltSize+nonceSize:], plaintext) {
		t.Fatal("ciphertext contains plaintext")
	}
	info, err := os.Stat(encryptedPath)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("encrypted file mode = %o, want 600", got)
	}

	if err := DecryptFile(encryptedPath, decryptedPath, password); err != nil {
		t.Fatalf("DecryptFile() error = %v", err)
	}
	decrypted, err := os.ReadFile(decryptedPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(decrypted, plaintext) {
		t.Fatalf("decrypted data = %q, want %q", decrypted, plaintext)
	}
	info, err = os.Stat(decryptedPath)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("decrypted file mode = %o, want 600", got)
	}
}

func TestWrongPasswordAndTamperingDoNotOverwriteOutput(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "archive.zip")
	encryptedPath := filepath.Join(dir, "archive.zip.enc")
	outputPath := filepath.Join(dir, "restored.zip")

	if err := os.WriteFile(inputPath, []byte("authenticated plaintext"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := encryptFile(inputPath, encryptedPath, []byte("right password")); err != nil {
		t.Fatal(err)
	}

	const originalOutput = "keep existing output"
	if err := os.WriteFile(outputPath, []byte(originalOutput), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := DecryptFile(encryptedPath, outputPath, []byte("wrong password")); err == nil {
		t.Fatal("DecryptFile() succeeded with wrong password")
	}
	got, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != originalOutput {
		t.Fatalf("wrong-password output changed to %q", got)
	}

	encrypted, err := os.ReadFile(encryptedPath)
	if err != nil {
		t.Fatal(err)
	}
	tampered := append([]byte(nil), encrypted...)
	tampered[len(tampered)-1] ^= 0xff
	tamperedPath := filepath.Join(dir, "tampered.enc")
	if err := os.WriteFile(tamperedPath, tampered, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := DecryptFile(tamperedPath, outputPath, []byte("right password")); err == nil {
		t.Fatal("DecryptFile() succeeded after ciphertext tampering")
	}
	got, err = os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != originalOutput {
		t.Fatalf("tampered output changed existing file to %q", got)
	}
}

func TestEncryptedDataRejectsCorruptHeaders(t *testing.T) {
	dir := t.TempDir()
	outputPath := filepath.Join(dir, "output.zip")
	tests := []struct {
		name string
		data []byte
	}{
		{name: "empty", data: nil},
		{name: "short header", data: bytes.Repeat([]byte{0x42}, saltSize+nonceSize-1)},
		{name: "header only", data: bytes.Repeat([]byte{0x42}, saltSize+nonceSize)},
		{name: "tag short", data: bytes.Repeat([]byte{0x42}, saltSize+nonceSize+15)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inputPath := filepath.Join(dir, tt.name+".enc")
			if err := os.WriteFile(inputPath, tt.data, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := DecryptFile(inputPath, outputPath, []byte("password")); err == nil {
				t.Fatal("DecryptFile() accepted corrupt encrypted data")
			}
		})
	}
}

func TestEncryptAndDecryptRejectEmptyPasswordAndSamePath(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "archive.zip")
	outputPath := filepath.Join(dir, "archive.zip.enc")
	if err := os.WriteFile(inputPath, []byte("plaintext"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := encryptFile(inputPath, outputPath, nil); err == nil {
		t.Fatal("encryptFile() accepted an empty password")
	}
	if err := encryptFile(inputPath, inputPath, []byte("password")); err == nil {
		t.Fatal("encryptFile() accepted identical input and output paths")
	}
	if err := DecryptFile(inputPath, inputPath, []byte("password")); err == nil {
		t.Fatal("DecryptFile() accepted identical input and output paths")
	}
}

func TestEncryptRejectsTraversalUserID(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "archive.zip")
	if err := os.WriteFile(inputPath, []byte("plaintext"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, userID := range []string{"", ".", "..", "../escaped", `..\escaped`, "user/name", "user\\name"} {
		t.Run(strings.ReplaceAll(userID, "/", "_"), func(t *testing.T) {
			if err := Encrypt(inputPath, userID, []byte("password")); err == nil {
				t.Fatalf("Encrypt() accepted unsafe user ID %q", userID)
			}
		})
	}

	if _, err := FindLastArchive("../escaped", "master"); err == nil {
		t.Fatal("FindLastArchive() accepted traversal user ID")
	}
}
