package main

import (
	"os"

	"github.com/andxyz/roomplan/internal/cli"
)

func main() {
	if err := cli.NewRootCommand().Execute(); err != nil {
		os.Exit(1)
	}
}
