// Package gpg
// Here we export subkeys, with the tool gpg:
// $ gpg --import subkeys
// $ gpg --armor --export-secret-keys alice > alice-secret-lesser.key
// $ gpg --armor --export alice > alice-public-lesser.key
package gpg

import (
	"fmt"
	"path/filepath"

	"ellyx/internal/zip"
)

func ExportSubkeys(key GpgKey, subkeys string, passBytes []byte) error {
	if key.IsStub {
		return nil
	}
	dirName := filepath.Dir(subkeys) // extract dir from subkeys
	lesserSecret := filepath.Join(dirName, "secret-lesser.key")
	lesserPublic := filepath.Join(dirName, "public-lesser.key")

	err := exportSecretKey(key.UserID, lesserSecret, passBytes)
	if err != nil {
		return fmt.Errorf("failed lesser secret keys %v", err)
	}

	err = exportPublicKey(key.UserID, lesserPublic)
	if err != nil {
		return fmt.Errorf("failed lesser public keys %v", err)
	}

	// Build zip
	archive, err := zip.Compress("lesser", dirName, []string{lesserSecret, lesserPublic})
	if err != nil {
		return err
	}

	// Encrypt it
	err = zip.Encrypt(archive, key.UserID, passBytes)
	if err != nil {
		return err
	}

	return nil
}
