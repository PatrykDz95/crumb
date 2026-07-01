package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func reflect(cmd Command) bool {
	fmt.Println("\n Before using AI")

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("What are you trying to achieve? ")
	goal, _ := reader.ReadString('\n')

	fmt.Print("What have you tried? ")
	tried, _ := reader.ReadString('\n')

	goal = strings.TrimSpace(goal)
	tried = strings.TrimSpace(tried)

	fmt.Println("\n--- Reflection ---")
	fmt.Println("Goal:", goal)
	fmt.Println("Tried:", tried)
	fmt.Println("------------------\n")

	// assume as completed if the user acknowledges that he has sinned and wrote something here
	return goal != "" || tried != ""
}
