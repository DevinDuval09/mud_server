package main

//FIXME: properly utilize sockets/socket streaming
import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

func receiver(character_name string, listener net.Listener) {
	var listen = true
	receive_status := make(chan bool)

	for listen {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Listen failed.")
			return
		}
		go handler(conn, character_name, receive_status)
		listen = <-receive_status

	}
}

func handler(conn net.Conn, name string, keep_listening chan bool) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	data, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Failed to get server response")
		keep_listening <- true
		return
	}
	if data == "logged out" {
		fmt.Println("Log out successful")
		keep_listening <- false
	}
	fmt.Println(strings.ReplaceAll(data, name, "you"))
	fmt.Println("What do you want to do?")
	keep_listening <- true
}

func client() {
	var command string
	var active = true
	fmt.Println("Would you like to start a game?")
	fmt.Scanln(&command)

	if command == "yes" {
		//connect
		conn, err := net.Dial("tcp", "localhost:60000")
		if err != nil {
			fmt.Println("Error connecting to server")
			return
		}
		defer conn.Close()
		fmt.Println("What is your character's name?")
		fmt.Scanln(&command)
		name := strings.Clone(command)
		listener, err := net.Listen("tcp", conn.LocalAddr().String())
		if err != nil {
			fmt.Println("Error setting up listener")
			return
		}

		go receiver(name, listener)

		_, err = conn.Write([]byte(fmt.Sprintf("%s:login\n", name)))
		if err != nil {
			fmt.Println("Error logging into server")
			return
		}

		for active {
			fmt.Scanln(&command)
			var cmd = fmt.Sprintf("%s:%s\n", name, command)
			_, err = conn.Write([]byte(cmd))
			if command == "quit" {
				fmt.Printf("Exiting")
				active = false
			}

		}
	}
}
