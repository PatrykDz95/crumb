package main

import (
	"fmt"
	"os"
	"os/exec"
)

type Command struct {
	Executable string
	Args       []string
}

func parseCommand(args []string) (Command, error) {
	if len(args) < 2 {
		return Command{}, fmt.Errorf("usage: crumb <tool> <args...>")
	}

	return Command{
		Executable: args[1],
		Args:       args[2:],
	}, nil
}

func execute(cmd Command) error {
	execCmd := exec.Command(cmd.Executable, cmd.Args...)

	execCmd.Stdout = os.Stdout
	execCmd.Stderr = os.Stderr
	execCmd.Stdin = os.Stdin

	return execCmd.Run()
}

func main() {
	cmd, err := parseCommand(os.Args)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	if shouldReflect(cmd) {
		reflect(cmd)
	}

	err = execute(cmd)
	if err != nil {
		fmt.Println("error:", err)
	}
}
