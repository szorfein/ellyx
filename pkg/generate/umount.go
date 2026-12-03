package generate

import (
	"fmt"
	"os"
	"text/template"
)

// 1. Define a struct to hold your dynamic variables
type UmountConfig struct {
	MountPoint string
}

// 2. Define the bash script using raw string literals (backticks `)
// This allows multiline strings without needing to escape \n
const bashScriptUmountTemplate = `#!/usr/bin/env bash

MOUNT_POINT="{{.MountPoint}}"
# Lazy unmount in case the drive was pulled out abruptly
/bin/umount -l "${MOUNT_POINT}" 2>/dev/null
`

// device e.g /dev/sdb1
func Umount() error {
	// 3. Populate your dynamic variables
	config := UmountConfig{
		MountPoint: "/media/ellyx-portal",
	}

	// 4. Parse the template
	tmpl, err := template.New("umount_script").Parse(bashScriptUmountTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse template: %v", err)
	}

	// 5. Create the output file
	scriptPath := "/tmp/usb-umount.sh"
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
