package main

import (
	"os"

	"itsy/internal/appruntime"
)

func main() {
	if appruntime.RunContact(os.Stdin, os.Stdout) != nil {
		os.Exit(1)
	}
}
