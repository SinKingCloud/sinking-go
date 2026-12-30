package main

import (
	"os"

	"server/app/command"
	"server/global"
)

func main() {
	server := &command.Server{}
	if err := server.Execute(os.Args[1:]); err != nil {
		global.App.Log.Fatal(err)
	}
}
