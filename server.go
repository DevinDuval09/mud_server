package mudserver

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
)

var (
	world *World
	once  sync.Once
)

func GetWorld() *World {
	once.Do(func() {
		//create world
		world = &World{}
	})
	return world
}

var player_addresses map[string]net.TCPAddr

type IncomingCommand struct {
	Command string
	Player  string
	Addr    string
}

type OutgoingResponse struct {
	Results string
	Addr    string
}

func gather_command(conn net.Conn, commands chan IncomingCommand) {
	reader := bufio.NewReader(conn)
	command, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Server error reading command")
		conn.Close().Error()
		return
	}
	var split_command = strings.Split(command, ":")
	commands <- IncomingCommand{
		Command: split_command[1],
		Player:  split_command[0],
		Addr:    conn.LocalAddr().String(),
	}

}

func process_command(commands chan IncomingCommand, responses chan OutgoingResponse) {
	world = GetWorld()
	command := <-commands
	var results = command.Command
	//handle command
	responses <- OutgoingResponse{
		Results: results,
		Addr:    command.Addr,
	}

}
func send(responses chan OutgoingResponse) {
	response := <-responses
	conn, err := net.Dial("tcp", response.Addr)
	if err != nil {
		fmt.Println("Failed to send response")
		return
	}
	conn.Write([]byte(response.Results))
}

func runServer() {
	var commandQueue = make(chan IncomingCommand)
	var responseQueue = make(chan OutgoingResponse)

	listener, err := net.Listen("tcp", "localhost:60000")
	if err != nil {
		fmt.Println("Error setting up server listener")
	}
	go process_command(commandQueue, responseQueue)
	go send(responseQueue)
	var running = true
	for running {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error on server listener")
			conn.Close()
		}
		defer conn.Close()
		go gather_command(conn, commandQueue)

	}

	//build world

}
