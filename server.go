package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

var (
	world *World
	once  sync.Once
)

func GetWorld() *World {
	once.Do(func() {
		//create world
		world = createTestWorld("Testworld")
	})
	return world
}

type OutgoingResponse struct {
	Results string
	Conn    net.Conn
}

func room_listener(conn net.Conn, announcements chan string) {
	defer conn.Close()
	for {
		message := <-announcements
		_, err := conn.Write([]byte(AppendMessage(message)))
		if err != nil {
			fmt.Println(fmt.Sprintf("Error sending announcement: %v\n", err))
		}
	}
}
func handle_player(conn net.Conn) {
	if tcpconn, ok := conn.(*net.TCPConn); ok {
		tcpconn.SetKeepAlive(true)
		tcpconn.SetKeepAlivePeriod(5 * time.Minute)
	}
	reader := bufio.NewReader(conn)
	var name string
	var player_active = true
	for player_active {
		command, err := reader.ReadString(END_OF_MESSAGE)
		if err != nil {
			fmt.Println("Server error reading command")
			fmt.Println(err)
			return
		}
		command = strings.Trim(command, "\n\t\r~")
		if len(command) < 1 {
			continue
		}
		fmt.Printf("Command: %s\n", command)
		var split_command = strings.Split(command, ":")
		if len(name) == 0 {
			name = strings.Clone(split_command[0])
		}
		world := GetWorld()
		fmt.Printf("%s got received world\n", name)
		var response = "What?"
		var test = strings.Trim(split_command[1], "\n\t\r")
		var tokens = strings.Split(test, " ")
		switch tokens[0] {
		case "login":
			response = fmt.Sprintf("You open your eyes. %s", world.MakeCharacter(name, world.Rooms[0]))
			var p = world.getPlayer(name)
			go room_listener(conn, p.IncomingMessage)
			world.Rooms[0].MakeAnnouncement(fmt.Sprintf("%s has appeared.", p.Name), p)
		case "move":
			var player = world.getPlayer(name)
			if player != nil {
				room := world.Locations[player.Name]
				fmt.Printf("Got room %s\n", room.Description)
				response = world.moveCharacter(player, room, tokens[1])
			} else {
				response = fmt.Sprintf("Server Error: could not locate player %s", name)
			}
		case "attack":
			var player = world.getPlayer(name)
			var room = world.Locations[player.Name]
			//make sure the target is in the room
			if room.ContainsCharacter(tokens[1]) {
				world.begin_combat(player, world.getPlayer(tokens[1]), room)
			} else {
				player.IncomingMessage <- fmt.Sprintf("There is no one named %s in this room.", tokens[1])
			}

		}
		//handle command
		fmt.Println("Sending response:")
		fmt.Println(AppendMessage(response))
		_, err = conn.Write([]byte(AppendMessage(response)))
		if err != nil {
			fmt.Printf("Error sending response: %v\n", err)
		}
		fmt.Printf("Message %s sent\n", response)
		if response == "log out" {
			conn.Close()
		}
	}
	return
}

func runServer() {

	listener, err := net.Listen("tcp", "localhost:60000")
	if err != nil {
		fmt.Println("Error setting up server listener")
	}
	var running = true
	for running {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error on server listener")
			conn.Close()
		}
		defer conn.Close()
		go handle_player(conn)
		fmt.Println("Received connection")

	}

}
