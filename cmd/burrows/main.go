// Command burrows inspects the Go build cache for the current worktree.
package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
)

const usage = "Usage: burrows status\n\nShow the active Go toolchain and build cache settings as JSON."

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	switch os.Args[1] {
	case "help", "-h", "--help":
		fmt.Println(usage)
	case "status":
		cmd := exec.CommandContext(context.Background(), "go", "env", "-json", "GOVERSION", "GOCACHE", "GOCACHEPROG", "GOFLAGS")
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			fmt.Fprintln(os.Stderr, "burrows: go env:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
}
