package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: golearncli <command> [arguments]")
		fmt.Println("Available commands: learn, math, time")
		return
	}

	command := os.Args[1]

	switch command {
	case "learn":
		handleLearnCommand(os.Args[2:])
	case "math":
		handleMathCommand(os.Args[2:])
	case "time":
		handleTimeCommand(os.Args[2:])
	default:
		fmt.Println("Unknown command:", command)
		fmt.Println("Try: learn, math, or time")
	}
}

// ----------------------
// LEARN Command
// ----------------------
func handleLearnCommand(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: golearncli learn <topic>")
		fmt.Println("Available topics: basics, variables, loops")
		return
	}

	topic := args[0]

	switch topic {
	case "basics":
		fmt.Println("📘 Go Basics: Go is a compiled, statically typed language made by Google.")
	case "variables":
		fmt.Println("📘 Variables: Declared with 'var' or ':=' and are strongly typed.")
	case "loops":
		fmt.Println("📘 Loops: Go only has 'for' loops! No while or do-while.")
	default:
		fmt.Println("Unknown topic:", topic)
	}
}

// ----------------------
// MATH Command
// ----------------------
func handleMathCommand(args []string) {
	if len(args) < 3 {
		fmt.Println("Usage: golearncli math <operation> <num1> <num2>")
		fmt.Println("Available operations: add, sub, mul, div")
		return
	}

	op := args[0]
	num1, err1 := strconv.Atoi(args[1])
	num2, err2 := strconv.Atoi(args[2])

	if err1 != nil || err2 != nil {
		fmt.Println("Please provide valid numbers.")
		return
	}

	switch op {
	case "add":
		fmt.Println("Result:", num1+num2)
	case "sub":
		fmt.Println("Result:", num1-num2)
	case "mul":
		fmt.Println("Result:", num1*num2)
	case "div":
		if num2 == 0 {
			fmt.Println("Cannot divide by zero.")
			return
		}
		fmt.Println("Result:", num1/num2)
	default:
		fmt.Println("Unknown operation:", op)
	}
}

// ----------------------
// TIME Command
// ----------------------
func handleTimeCommand(args []string) {
	fmt.Println("🕒 Current Time:", time.Now().Format("15:04:05 MST"))
}
