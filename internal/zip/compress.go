// Package zip  make archive with gpg keys
package zip

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// enumeration
type Prefix string

const (
	PrefixMaster Prefix = "master"
	PrefixLesser Prefix = "lesser"
)

func parsePrefix(s string) (Prefix, error) {
	switch Prefix(s) {
	case PrefixMaster, PrefixLesser:
		return Prefix(s), nil
	default:
		return "", errors.New("invalid prefix: must be 'master' or 'lesser'")
	}
}

// files := []string{"file1.txt", "file2.txt", "file3.txt", "file4.txt", "file5.txt"}
func Compress(prefix string, dir string, files []string) (archive string, err error) {
	for _, name := range files {
		if _, err := os.Stat(name); os.IsNotExist(err) {
			return "", fmt.Errorf("compress archive with file %s, not exist", name)
		}
	}

	parsedPrefix, err := parsePrefix(prefix)
	if err != nil {
		return "", fmt.Errorf("invalid prefix %s", prefix)
	}
	// 1. Create the dynamic filename (e.g., "2026-12-05_archive.zip")
	archiveName := time.Now().Format("2006-01-02") + "_" + string(parsedPrefix) + "-archive.zip"
	fullPath := filepath.Join(dir, archiveName)

	// 2. Create the output zip file
	out, _ := os.Create(fullPath)
	defer func() { _ = out.Close() }()

	// 2. Create the zip writer
	zw := zip.NewWriter(out)
	defer func() { _ = zw.Close() }() // Crucial: flushes the zip directory to disk

	// 3. Loop through the 5 files and copy them into the archive
	for _, name := range files {
		src, _ := os.Open(name)
		dst, _ := zw.Create(filepath.Base(name))
		_, err := io.Copy(dst, src)
		if err != nil {
			return "", err
		}
		_ = src.Close() // Close immediately to prevent file descriptor leaks
	}

	return fullPath, nil
}

// Because the filename starts with YYYY-MM-DD, standard alphabetical sorting (sort.Strings()) will sort them from oldest to newest.︎
// Example of sorting newest to older in your later code:
func SortRecent(files []string) {
	sort.Slice(files, func(i, j int) bool {
		return files[i] > files[j] // Reverses the alphabetical sort
	})
}
