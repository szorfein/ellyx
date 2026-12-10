// Package tools
// This part check if /media/ellyx-portal is mounted
package tools

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// IsMounted checks if a specific path is currently mounted.
// It returns (isMounted, deviceName, error)
func IsMounted(mountPoint string) (bool, string, error) {
	file, err := os.Open("/proc/mounts")
	if err != nil {
		return false, "", fmt.Errorf("failed to open /proc/mounts: %w", err)
	}
	defer func() { _ = file.Close() }()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		// /proc/mounts format: device mountpoint fstype options dump pass
		if len(fields) >= 2 && fields[1] == mountPoint {
			return true, fields[0], nil // fields[0] is the device (e.g., /dev/sdb1)
		}
	}

	if err := scanner.Err(); err != nil {
		return false, "", fmt.Errorf("error reading /proc/mounts: %w", err)
	}

	return false, "", nil
}
