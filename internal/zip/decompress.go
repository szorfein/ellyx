package zip

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Unzip extracts the contents of a zip file to the specified destination directory.
func Unzip(src string, dest string) error {
	fmt.Printf("Extracting %s to %s...\n", src, dest)

	// 1. Open the zip file
	r, err := zip.OpenReader(src)
	if err != nil {
		return fmt.Errorf("failed to open zip file: %w", err)
	}
	defer func() { _ = r.Close() }()

	// 2. Clean the destination path to ensure consistent formatting
	dest = filepath.Clean(dest)

	// 3. Iterate through each file in the zip archive
	for _, f := range r.File {
		// Construct the full target path
		fpath := filepath.Join(dest, f.Name)

		// 4. SECURITY CHECK: Prevent Zip Slip (Directory Traversal)
		// Ensure the resolved path is strictly within the destination directory
		if !strings.HasPrefix(fpath, dest+string(os.PathSeparator)) {
			return fmt.Errorf("illegal file path: %s", fpath)
		}

		// 5. Handle directories
		if f.FileInfo().IsDir() {
			// Create directory with the same permissions as in the zip
			if err := os.MkdirAll(fpath, f.Mode()); err != nil {
				return fmt.Errorf("failed to create directory %s: %w", fpath, err)
			}
			continue
		}

		// 6. Handle files
		// Ensure the parent directory exists before creating the file
		if err := os.MkdirAll(filepath.Dir(fpath), os.ModePerm); err != nil {
			return fmt.Errorf("failed to create parent directory for %s: %w", fpath, err)
		}

		// Open the file inside the zip
		rc, err := f.Open()
		if err != nil {
			return fmt.Errorf("failed to open zip entry %s: %w", f.Name, err)
		}

		// Create the target file on disk, preserving original permissions
		outFile, err := os.OpenFile(fpath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			_ = rc.Close()
			return fmt.Errorf("failed to create file %s: %w", fpath, err)
		}

		fmt.Println("Unzip file:", fpath)

		// Copy the contents from the zip to the new file
		_, err = io.Copy(outFile, rc)

		// Close both readers
		_ = rc.Close()
		_ = outFile.Close()

		if err != nil {
			return fmt.Errorf("failed to write file %s: %w", fpath, err)
		}
	}

	fmt.Println("Successfully extracted all files!")
	return nil
}
