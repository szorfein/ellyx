package generate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGetUSBIDs(t *testing.T) {
	root := t.TempDir()
	devicePath := filepath.Join(root, "sys", "devices", "pci", "usb1", "1-1", "1-1:1.0", "host0", "target0", "block", "sda")
	usbPath := filepath.Join(root, "sys", "devices", "pci", "usb1", "1-1")
	sysBlockPath := filepath.Join(root, "sys", "block", "sda")

	if err := os.MkdirAll(devicePath, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(usbPath, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(sysBlockPath, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string]string{"idVendor": "abcd\n", "idProduct": "1234\n"} {
		if err := os.WriteFile(filepath.Join(usbPath, name), []byte(value), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(devicePath, filepath.Join(sysBlockPath, "device")); err != nil {
		t.Fatal(err)
	}

	vid, pid := getUSBIDs(sysBlockPath)
	if vid != "abcd" || pid != "1234" {
		t.Fatalf("getUSBIDs() = (%q, %q), want (%q, %q)", vid, pid, "abcd", "1234")
	}

	if err := os.WriteFile(filepath.Join(usbPath, "idVendor"), []byte(`abcd" RUN+="evil"`), 0o644); err != nil {
		t.Fatal(err)
	}
	vid, pid = getUSBIDs(sysBlockPath)
	if vid != "" || pid != "" {
		t.Fatalf("getUSBIDs() with malformed vendor ID = (%q, %q), want empty IDs", vid, pid)
	}
}

func TestWriteUdevRule(t *testing.T) {
	outputPath := filepath.Join(t.TempDir(), "99-usb.rules")
	if err := writeUdevRule(outputPath, UdevConfig{VID: "abcd", PID: "1234"}); err != nil {
		t.Fatalf("writeUdevRule() error = %v", err)
	}

	rule, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rule), `ATTRS{idVendor}=="abcd", ATTRS{idProduct}=="1234"`) {
		t.Fatalf("generated rule does not contain expected USB IDs:\n%s", rule)
	}
	info, err := os.Stat(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o644 {
		t.Fatalf("generated file permissions = %04o, want 0644", got)
	}
}

func TestWriteUdevRuleRejectsInvalidIDs(t *testing.T) {
	outputPath := filepath.Join(t.TempDir(), "99-usb.rules")
	for _, config := range []UdevConfig{
		{VID: `abcd" RUN+="evil"`, PID: "1234"},
		{VID: "abcd", PID: ""},
		{VID: "abcde", PID: "1234"},
		{VID: "abcd", PID: "12g4"},
	} {
		if err := writeUdevRule(outputPath, config); err == nil {
			t.Errorf("writeUdevRule(%+v) succeeded, want invalid ID error", config)
		}
		if _, err := os.Stat(outputPath); !os.IsNotExist(err) {
			t.Errorf("invalid ID created or modified output file (stat error = %v)", err)
		}
	}
}

func TestWriteUdevRuleDoesNotFollowOutputSymlink(t *testing.T) {
	dir := t.TempDir()
	outputPath := filepath.Join(dir, "99-usb.rules")
	targetPath := filepath.Join(dir, "target")
	if err := os.WriteFile(targetPath, []byte("keep me"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(targetPath, outputPath); err != nil {
		t.Fatal(err)
	}

	if err := writeUdevRule(outputPath, UdevConfig{VID: "abcd", PID: "1234"}); err != nil {
		t.Fatalf("writeUdevRule() error = %v", err)
	}
	target, err := os.ReadFile(targetPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(target) != "keep me" {
		t.Fatalf("symlink target was changed: %q", target)
	}
	info, err := os.Lstat(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		t.Fatal("output path is still a symlink")
	}
}
