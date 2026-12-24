package main

import (
	"fmt"
	"os"

	"server/app/command"
)

func main() {
	server := &command.Server{}
	if err := server.Execute(os.Args[1:]); err != nil {
		if _, writeErr := fmt.Fprintln(os.Stderr, err); writeErr != nil {
			os.Exit(2)
		}
		os.Exit(1)
	}
}
