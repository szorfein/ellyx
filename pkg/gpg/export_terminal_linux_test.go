//go:build linux

package gpg

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestReadPasswordMaskedTerminal(t *testing.T) {
	if os.Getenv("ELLYX_PASSWORD_TEST_HELPER") == "1" {
		password, err := ReadPasswordMasked("Password: ")
		result := os.NewFile(3, "result")
		_, _ = fmt.Fprintf(result, "%x|%v", password, err)
		clear(password)
		_ = result.Close()
		os.Exit(0)
	}

	for _, tt := range []struct {
		name, input, output, result string
	}{
		{"success", "s3cr3t\r", "Password: ******\n", "733363723374|<nil>"},
		{"interrupt", "secret\x03", "Password: ******\n", "|interrupted by user"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fd, err := unix.Open("/dev/ptmx", unix.O_RDWR|unix.O_NOCTTY|unix.O_CLOEXEC, 0)
			if err != nil {
				t.Fatalf("open PTY: %v", err)
			}
			master := os.NewFile(uintptr(fd), "ptmx")
			defer func() { _ = master.Close() }()
			if err := unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK, 0); err != nil {
				t.Fatal(err)
			}
			n, err := unix.IoctlGetInt(fd, unix.TIOCGPTN)
			if err != nil {
				t.Fatal(err)
			}
			slave, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", n), os.O_RDWR, 0)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = slave.Close() }()
			before, err := unix.IoctlGetTermios(int(slave.Fd()), unix.TCGETS)
			if err != nil {
				t.Fatal(err)
			}
			if before.Lflag&(unix.ECHO|unix.ICANON) != unix.ECHO|unix.ICANON {
				t.Fatal("test terminal must start with echo and canonical mode enabled")
			}
			resultRead, resultWrite, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resultRead.Close() }()
			defer func() { _ = resultWrite.Close() }()

			cmd := exec.Command(os.Args[0], "-test.run=^TestReadPasswordMaskedTerminal$")
			cmd.Env = append(os.Environ(), "ELLYX_PASSWORD_TEST_HELPER=1")
			cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
			cmd.ExtraFiles = []*os.File{resultWrite}
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if cmd.ProcessState == nil {
					_ = cmd.Process.Kill()
					_ = cmd.Wait()
				}
			}()
			_ = resultWrite.Close()
			output := make(chan string, 1)
			go func() {
				data, _ := io.ReadAll(master)
				output <- string(data)
			}()

			deadline := time.Now().Add(5 * time.Second)
			for {
				state, err := unix.IoctlGetTermios(int(slave.Fd()), unix.TCGETS)
				if err != nil {
					t.Fatal(err)
				}
				if state.Lflag&(unix.ECHO|unix.ICANON) == 0 {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("terminal did not enter raw mode")
				}
				time.Sleep(time.Millisecond)
			}
			if _, err := master.Write([]byte(tt.input)); err != nil {
				t.Fatal(err)
			}
			if err := cmd.Wait(); err != nil {
				t.Fatal(err)
			}
			after, err := unix.IoctlGetTermios(int(slave.Fd()), unix.TCGETS)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(before, after) {
				t.Fatal("terminal state was not restored")
			}
			result, err := io.ReadAll(resultRead)
			if err != nil {
				t.Fatal(err)
			}
			if string(result) != tt.result {
				t.Fatalf("result = %q, want %q", result, tt.result)
			}
			_ = slave.Close()
			select {
			case got := <-output:
				if strings.ReplaceAll(got, "\r\n", "\n") != tt.output {
					t.Fatalf("terminal output = %q, want %q", got, tt.output)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("timed out reading terminal output")
			}
		})
	}
}
