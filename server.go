package main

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
		world = createTestWorld()
	})
	return world
}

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
		conn.Close()
		return
	}
	fmt.Println(fmt.Sprintf("Received: %s", command))
	var split_command = strings.Split(command, ":")
	for i := range split_command {
		fmt.Println(split_command[i])
	}
	commands <- IncomingCommand{
		Command: split_command[1],
		Player:  split_command[0],
		Addr:    conn.RemoteAddr().String(),
	}

}

func process_command(commands chan IncomingCommand, responses chan OutgoingResponse) {
	world = GetWorld()
	command := <-commands
	fmt.Println(fmt.Sprintf("Processing command: %s from %s", command.Command, command.Player))
	var response = "What?"
	var test = strings.Trim(command.Command, "\n\t")
	var tokens = strings.Split(test, " ")
	switch tokens[0] {
	case "login":
		response = fmt.Sprintf("You open your eyes. %s", world.createCharacter(command.Player, world.Rooms[0]))
	case "move":
		var player = world.getPlayer(command.Player)
		if player != nil {
			var room = world.Locations[player]
			response = world.moveCharacter(player, room, tokens[1])
		} else {
			response = fmt.Sprintf("Server Error: could not locate player %s", command.Player)
		}

	}
	fmt.Println(fmt.Sprintf("Response: %s", response))
	//handle command
	responses <- OutgoingResponse{
		Results: fmt.Sprintf("%s\n", response),
		Addr:    command.Addr,
	}

}
func send(responses chan OutgoingResponse) {
	response := <-responses
	fmt.Println(fmt.Sprintf("Sending response: %s to %s", response.Results, response.Addr))
	conn, err := net.Dial("tcp", response.Addr)
	defer conn.Close()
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
		fmt.Println("Received connection")
		defer conn.Close()
		go gather_command(conn, commandQueue)

	}

}
