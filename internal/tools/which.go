package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Search in PATH if the command exist
func Which(command string) (bool, error) {
	pathEnv := os.Getenv("PATH")
	paths := strings.Split(pathEnv, string(os.PathListSeparator))
	for _, dir := range paths {
		fullPath := filepath.Join(dir, command)
		fileInfo, err := os.Stat(fullPath)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return false, err
		}
		if fileInfo.Mode().Perm()&0o111 != 0 {
			// fmt.Println(fullPath)
			return true, nil
		}
	}
	return false, fmt.Errorf("%s not found in PATH", command)
}
