package main

import (
	"flag"
	"fmt"
	"os"

	"ellyx/internal/app"
	"ellyx/internal/tools"
	"ellyx/internal/zip"
	"ellyx/pkg/generate"
	"ellyx/pkg/gpg"
)

func checkErr(msg string, err error) {
	if err != nil {
		if msg != "" {
			fmt.Println(msg, err)
		} else {
			fmt.Println(err)
		}
		os.Exit(1)
	}
}

func quitIfExist(recipient string) {
	// check if the Master (or a Stub) is not alrealy present, gpg.Check() would return false
	status, err := gpg.Check(recipient)
	checkErr("", err)

	if status.IsPresent { // TODO: also check if the key is a "stub"
		fmt.Println("Key is alrealy on the system", recipient)
		os.Exit(0)
	}
}

func withMaster(key string) {
	if key == "" {
		return
	}

	encArchive, err := zip.FindLastArchive(key, "master")
	checkErr("No master archive available", err)

	fmt.Println("Summoning master key:", encArchive)
	err = gpg.ImportLastMaster(key, encArchive)
	checkErr("", err)
}

func withLesser(key string) {
	if key == "" {
		return
	}
	encArchive, err := zip.FindLastArchive(key, "lesser")
	checkErr("No lesser archive available", err)

	fmt.Println("Summoning lesser key:", key)
	err = gpg.ImportLesserKey(key, encArchive)
	checkErr("", err)
}

func withExpulse(key string) {
	if key == "" {
		return
	}
	fmt.Println("Expulsing key:", key)
	status, err := gpg.Check(key)
	checkErr("", err)

	if !status.IsPresent {
		fmt.Println("Key is not on the system", status.KeyID)
		os.Exit(0)
	}
	err = gpg.Expulse(*status)
	checkErr("", err)
}

func withSelect(key string) {
	if key == "" {
		return
	}
	fmt.Println("Select your key from:", key)
	quitIfExist(key)

	fmt.Printf("No key present %s...\n", key)
}

func dispellKey(key string) {
	if key == "" {
		return
	}
	fmt.Println("Dispelling key:", key)
	status, err := gpg.Check(key)
	checkErr("", err)

	err = gpg.OnlyCleanOP(*status)
	checkErr("", err)

	os.Exit(0)
}

func scriptMount(portal string) {
	err := generate.Mount(portal)
	checkErr("", err)
}

func scriptUmount() {
	err := generate.Umount()
	checkErr("", err)
}

func scriptUdev(portal string) {
	err := generate.Udev(portal)
	checkErr("", err)
}

func genUdev(portal string) {
	if portal == "" {
		return
	}

	fmt.Println("Generate udev for", portal, ">> /tmp/udev-rules")
	scriptUdev(portal)
	scriptMount(portal)
	scriptUmount()

	os.Exit(0)
}

func checkCommands() {
	commands := []string{"gpg"} // Add gocryptfs later
	for _, command := range commands {
		ret, err := tools.Which(command)
		if err != nil {
			fmt.Printf(" [Err] %s\n", err)
			os.Exit(1)
		}
		if !ret {
			fmt.Printf(" [Err] %s is no found\n", command)
			os.Exit(1)
		}
	}
}

func main() {
	mkey := flag.String("summon-master", "", "Import the last master key <recipient>")
	lkey := flag.String("summon-lesser", "", "Import the last lesser key <recipient>")
	choo := flag.String("summon-select", "", "Import a <full-path-archive> key from /media/ellyx")
	expl := flag.String("expulse", "", "Expulse key <recipient> to portal, creating master & lesser")
	disp := flag.String("dispell", "", "Clean GPG Key <recipient> from system, dungerous action")
	hude := flag.String("create-portal", "", "Generate udev rule for <path device>")
	flag.Parse()

	fmt.Printf(">> Checking if command are installed: gpg...")
	checkCommands()
	fmt.Printf(" [Ok]\n")

	genUdev(*hude)
	dispellKey(*disp)

	// For all other options, check if mountpoint exist and mounted
	target := "/media/ellyx-portal"

	mounted, device, err := tools.IsMounted(target)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if !mounted {
		fmt.Printf("❌ Nothing is mounted at %s\n", target)

		// Optional: Check if the directory even exists
		if _, statErr := os.Stat(target); os.IsNotExist(statErr) {
			fmt.Printf("   (Note: The directory %s does not exist)\n   You need to create portal first with: --create-portal <path>\n", target)
		}

		fmt.Printf("\nEllyx v%s\n", app.Version())
		os.Exit(1)
	}

	fmt.Printf("✅ Success: %s is mounted at %s\n", device, target)
	withMaster(*mkey)
	withLesser(*lkey)
	withExpulse(*expl)
	withSelect(*choo)

	fmt.Printf("\nEllyx v%s\n", app.Version())
	os.Exit(0)
}
