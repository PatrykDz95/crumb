package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func reflect(cmd Command) {
	fmt.Println("\nBefore using AI")

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("What are you trying to achieve? ")
	goal, _ := reader.ReadString('\n')

	fmt.Print("What have you tried? ")
	tried, _ := reader.ReadString('\n')

	goal = strings.TrimSpace(goal)
	tried = strings.TrimSpace(tried)

	fmt.Println("\n---")
	fmt.Println("Goal:", goal)
	fmt.Println("Tried:", tried)
	fmt.Println("---\n")
}

func shouldReflect(cmd Command) bool {
	if len(cmd.Args) == 0 {
		return false
	}

	// ignore flags
	if cmd.Args[0] == "--continue" ||
		cmd.Args[0] == "--resume" ||
		cmd.Args[0] == "--help" {
		return false
	}

	return true
}
