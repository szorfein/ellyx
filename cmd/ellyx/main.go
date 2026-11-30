package main

import (
	"fmt"
	"os"

	"ellyx/internal/tools"
)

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
	fmt.Println("Hello, I'm Ellyx")

	fmt.Printf(">> Checking if command are installed: gpg...")
	checkCommands()
	fmt.Printf(" [Ok]\n")
}
