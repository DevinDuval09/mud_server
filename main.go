package main

import (
	"fmt"
	"os"
)

const END_OF_MESSAGE = '~'

func AppendMessage(message string) string {
	//prepare a message for sending by appending the END_OF_MESSAGE constant
	return fmt.Sprintf("%s%c", message, END_OF_MESSAGE)
}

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
