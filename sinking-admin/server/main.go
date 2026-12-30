package main

import (
	"fmt"
	"os"

	"server/app/command"
	"server/global"
)

func main() {
	server := &command.Server{}
	if err := server.Execute(os.Args[1:]); err != nil {
		if server.IsService {
			global.App.Log.Println(err)
		} else if _, writeErr := fmt.Fprintln(os.Stderr, err); writeErr != nil {
			os.Exit(2)
		}
		os.Exit(1)
	}
}
