package main

import (
	"os"

	"github.com/jr/multirar/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}