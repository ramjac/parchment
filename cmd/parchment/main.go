package main

import (
	"os"

	"github.com/ramjac/parchment/internal/cli"
)

func main() {
	err := cli.Run(os.Stdout, os.Stderr)
	cli.Close()
	if err != nil {
		os.Exit(1)
	}
}
