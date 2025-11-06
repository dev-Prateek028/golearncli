package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("🧠 Welcome to GoLearnCLI!")
	fmt.Println("Type a command (help, hello, exit):")

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("> ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch input {
		case "help":
			fmt.Println("Available commands:")
			fmt.Println("  hello - Greets you")
			fmt.Println("  exit  - Quit the CLI")

		case "hello":
			fmt.Println("👋 Hello, Go developer!")

		case "exit":
			fmt.Println("👋 Goodbye!")
			os.Exit(0)

		default:
			fmt.Println("❌ Unknown command. Type 'help' to see available commands.")
		}
	}
}
