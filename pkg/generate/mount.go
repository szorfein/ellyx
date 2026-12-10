package generate

import (
	"fmt"
	"os"
	"os/user"
	"text/template"
)

// MountConfig define a struct to hold your dynamic variables
type MountConfig struct {
	Device     string
	MountPoint string
	UserID     string
	GroupID    string
}

// 2. Define the bash script using raw string literals (backticks `)
// This allows multiline strings without needing to escape \n
const bashScriptTemplate = `#!/usr/bin/env bash

DEVBASE="${1}"
DEVICE="/dev/${DEVBASE}"
MOUNT_POINT="{{.MountPoint}}"

# Exit if already mounted
grep -q "${DEVICE}" /proc/mounts && exit 0

mkdir -p "${MOUNT_POINT}"

# Mount and chown for ext4 in the background
(
    sleep 1 &&
    /bin/mount "${DEVICE}" "${MOUNT_POINT}" &&
    /bin/chown {{.UserID}}:{{.GroupID}} "${MOUNT_POINT}"
) > /dev/null 2>&1 &
`

// Mount argument device e.g /dev/sdb1
func Mount(device string) error {
	// TODO check device exist
	currentUser, err := user.Current()
	if err != nil {
		return fmt.Errorf("failed getting current user: %v", err)
	}
	// 3. Populate your dynamic variables
	config := MountConfig{
		Device:     device, // You can pass your dynamic device path here
		MountPoint: "/media/ellyx-portal",
		UserID:     currentUser.Uid,
		GroupID:    currentUser.Gid,
	}

	// 4. Parse the template
	tmpl, err := template.New("mount_script").Parse(bashScriptTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse template: %v", err)
	}

	// 5. Create the output file
	scriptPath := "/tmp/usb-mount.sh"
	file, err := os.Create(scriptPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %v", err)
	}

	defer func() { _ = file.Close() }()

	// 6. Make the script executable (chmod +x)
	// udev will silently fail if the script isn't executable!
	if err := file.Chmod(0o755); err != nil {
		return fmt.Errorf("failed to chmod file: %v", err)
	}

	// 7. Execute the template, writing the result directly to the file
	if err := tmpl.Execute(file, config); err != nil {
		return fmt.Errorf("failed to execute template: %v", err)
	}

	fmt.Printf(">> Successfully generated executable script at %s\n", scriptPath)
	fmt.Println("Copy this script at /usr/local/bin/")
	return nil
}
