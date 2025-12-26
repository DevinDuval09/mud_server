package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("Main")
	switch os.Args[1] {
	case "server":
		runServer()
		os.Exit(0)
	case "client":
		client()
		os.Exit(0)
	default:
		fmt.Println("Args: 'server' to start server, 'client' to start client")
	}
}
