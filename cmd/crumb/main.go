package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type Usage struct {
	Tool                string
	Time                time.Time
	ReflectionCompleted bool
}
type Command struct {
	Executable string
	Args       []string
}

type State struct {
	LastUsage time.Time `json:"last_usage"`
	Count     int       `json:"count"`
}

func loadState() (State, error) {
	path := filepath.Join(os.Getenv("HOME"), ".crumb", "state.json")

	data, err := os.ReadFile(path)
	if err != nil {
		return State{}, nil // no file = first run
	}

	var s State
	err = json.Unmarshal(data, &s)
	return s, err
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

func saveUsage(u Usage) error {
	dir := filepath.Join(os.Getenv("HOME"), ".crumb")
	file := filepath.Join(dir, "usage.jsonl")

	// create if it does not exist
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	f, err := os.OpenFile(file, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	// serialize to JSON
	data, err := json.Marshal(u)
	if err != nil {
		return err
	}

	// save + newline (JSONL)
	_, err = f.Write(append(data, '\n'))
	return err
}

func saveState(s State) error {
	dir := filepath.Join(os.Getenv("HOME"), ".crumb")
	file := filepath.Join(dir, "state.json")

	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := json.Marshal(s)
	if err != nil {
		return err
	}

	return os.WriteFile(file, data, 0644)
}

func checkLimiter() bool {
	state, _ := loadState()

	now := time.Now()

	// if first run
	if state.LastUsage.IsZero() {
		return true
	}

	// for now 30 sec cooldown
	if now.Sub(state.LastUsage) < 30*time.Second {
		fmt.Println("\n AI cooldown active (wait a bit)")
		return false
	}

	return true
}

func updateState() {
	state, _ := loadState()

	state.LastUsage = time.Now()
	state.Count++

	_ = saveState(state)
}

func showStats() {
	file := filepath.Join(os.Getenv("HOME"), ".crumb", "usage.jsonl")

	data, err := os.ReadFile(file)
	if err != nil {
		fmt.Println("no usage data yet")
		return
	}

	lines := bytes.Split(data, []byte("\n"))

	total := 0
	reflections := 0
	tools := map[string]int{}

	for _, line := range lines {
		if len(line) == 0 {
			continue
		}

		var u Usage
		if err := json.Unmarshal(line, &u); err != nil {
			continue
		}

		total++
		tools[u.Tool]++

		if u.ReflectionCompleted {
			reflections++
		}
	}

	fmt.Println("\nCrumb Stats")
	fmt.Println("Total AI calls:", total)

	if total > 0 {
		fmt.Println("Reflection rate:", (reflections*100)/total, "%")
	}

	// most used tool
	maxTool := ""
	max := 0

	for k, v := range tools {
		if v > max {
			max = v
			maxTool = k
		}
	}

	fmt.Println("Most used tool:", maxTool)

	score := dependencyScore()

	if score < 0.3 {
		fmt.Println("Status: Independent thinking dominant")
	} else if score < 0.7 {
		fmt.Println("Status: Balanced AI usage")
	} else {
		fmt.Println("Status: High AI dependency")
	}

	fmt.Println("\nDependency Score:", score)
}

func shouldReflect(cmd Command) bool {
	// don't reflect on empty strings
	if len(cmd.Args) == 0 {
		return false
	}

	first := cmd.Args[0]

	// ignore those commands
	if first == "--continue" ||
		first == "--resume" ||
		first == "--help" ||
		first == "--version" {
		return false
	}

	return true
}

func dependencyScore() float64 {
	file := filepath.Join(os.Getenv("HOME"), ".crumb", "usage.jsonl")

	data, err := os.ReadFile(file)
	if err != nil {
		return 0
	}

	lines := bytes.Split(data, []byte("\n"))

	totalAI := 0
	reflections := 0

	for _, line := range lines {
		if len(line) == 0 {
			continue
		}

		var u Usage
		if err := json.Unmarshal(line, &u); err != nil {
			continue
		}

		totalAI++

		if u.ReflectionCompleted {
			reflections++
		}
	}

	if totalAI == 0 {
		return 0
	}

	return float64(totalAI-reflections) / float64(totalAI)
}

func main() {
	cmd, err := parseCommand(os.Args)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	switch cmd.Executable {

	case "stats":
		showStats()
		return

	default:
		// 🔥 limiter przed wszystkim
		if !checkLimiter() {
			return
		}

		reflectionDone := false

		if shouldReflect(cmd) {
			reflectionDone = reflect(cmd)
		}

		err := execute(cmd)
		if err != nil {
			fmt.Println("error:", err)
			return
		}

		usage := Usage{
			Tool:                cmd.Executable,
			Time:                time.Now(),
			ReflectionCompleted: reflectionDone,
		}

		_ = saveUsage(usage)
		updateState()

		fmt.Printf("\n Usage recorded: %+v\n", usage)
	}
}
