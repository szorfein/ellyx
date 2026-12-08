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

func withMaster(key string, portal string) {
	if key == "" || portal == "" {
		return
	}
	encArchive, err := zip.FindLastMaster(key)
	checkErr("No master archive available", err)

	fmt.Println("Summoning master key:", encArchive)
	err = gpg.ImportLastMaster(key, encArchive)
	checkErr("", err)
}

func withLesser(key string, portal string) {
	if key == "" || portal == "" {
		return
	}
	fmt.Println("Summoning lesser key:", key, "portal:", portal)
	quitIfExist(key)
	fmt.Printf("No key present, checking the key on portal %s...\n", portal)
}

func withExpulse(key string, portal string) {
	if key == "" || portal == "" {
		return
	}
	fmt.Println("Expulsing key:", key, "portal:", portal)
	status, err := gpg.Check(key)
	checkErr("", err)

	if !status.IsPresent {
		fmt.Println("Key is not on the system", status.KeyID)
		os.Exit(0)
	}
	err = gpg.Expulse(*status)
	checkErr("", err)
}

func withSelect(key string, portal string) {
	if key == "" || portal == "" {
		return
	}
	fmt.Println("Select your key from:", key, "portal:", portal)
	quitIfExist(key)
	fmt.Printf("No key present, checking the key on portal %s...\n", portal)
}

func cleanPortal(clean bool, portal string) {
	if !clean || portal == "" {
		return
	}
	fmt.Println("Cleaning portal", portal)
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

func genUdev(gen bool, portal string) {
	if !gen || portal == "" {
		return
	}

	fmt.Println("Generate udev for", portal, ">> /tmp/udev-rules")
	scriptUdev(portal)
	scriptMount(portal)
	scriptUmount()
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
	mkey := flag.String("summon-master", "", "Import the last master key recipient")
	lkey := flag.String("summon-lesser", "", "Import the last lesser key recipient")
	choo := flag.String("summon-select", "", "Import a specific key from recipient, interactive")
	expl := flag.String("expulse", "", "Expulse key recipient to portal")
	port := flag.String("portal", "", "Device portal to use")
	disp := flag.Bool("dispell", false, "Clean portal")
	hude := flag.Bool("help-udev", false, "Generate udev rule to use")
	flag.Parse()

	fmt.Printf(">> Checking if command are installed: gpg...")
	checkCommands()
	fmt.Printf(" [Ok]\n")

	withMaster(*mkey, *port)
	withLesser(*lkey, *port)
	withExpulse(*expl, *port)
	withSelect(*choo, *port)
	cleanPortal(*disp, *port)
	genUdev(*hude, *port)

	fmt.Printf("\nEllyx v%s\n", app.Version())
	os.Exit(0)
}
