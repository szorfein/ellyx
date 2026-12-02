package generate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// if permission error (read /sys), you should add user in special group (disk?)
// Other solution to detect vendorId and productId is to use https://github.com/jaypipes/ghw
func Udev(portal string) error {
	devName := filepath.Base(portal)
	sysBlockPath := filepath.Join("/sys/block", devName)

	// Check if the device exists
	if _, err := os.Stat(sysBlockPath); os.IsNotExist(err) {
		return fmt.Errorf("device /dev/%s does not exist", devName)
	}

	// Get USB VID and PID (Only works if the drive is connected via USB)
	vid, pid := getUSBIDs(sysBlockPath)
	if vid == "" && pid == "" {
		return fmt.Errorf("not a USB device (or USB IDs not exposed in sysfs)")
	}

	fmt.Printf("\n--- USB Identity (If applicable) ---\n")
	fmt.Printf("USB Vendor ID:  %s\n", vid)
	fmt.Printf("USB Product ID: %s\n", pid)
	return nil
}

// getUSBIDs walks up the sysfs tree to find the parent USB device and reads its IDs
func getUSBIDs(sysBlockPath string) (string, string) {
	// The 'device' folder is a symlink to the actual hardware path in /sys/devices/...
	devicePath := filepath.Join(sysBlockPath, "device")
	absPath, err := filepath.EvalSymlinks(devicePath)
	if err != nil {
		return "", ""
	}

	// Walk up the directory tree until we find a folder containing 'idVendor'
	for {
		vidPath := filepath.Join(absPath, "idVendor")
		pidPath := filepath.Join(absPath, "idProduct")

		if _, err := os.Stat(vidPath); err == nil {
			vid, _ := os.ReadFile(vidPath)
			pid, _ := os.ReadFile(pidPath)
			return strings.TrimSpace(string(vid)), strings.TrimSpace(string(pid))
		}

		// Move up one directory level
		parent := filepath.Dir(absPath)

		// Stop if we hit the root or /sys (meaning it's not a USB device)
		if parent == absPath || parent == "/sys" || parent == "/" {
			break
		}
		absPath = parent
	}
	return "", ""
}
