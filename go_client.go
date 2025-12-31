package main

//FIXME: properly utilize sockets/socket streaming
import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"time"
)

func receiver(name string, conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	for {
		data, err := reader.ReadString(END_OF_MESSAGE)
		if err != nil {
			if err == io.EOF {
				fmt.Println("Server terminated connection.")
				conn.Close()
				return
			} else {
				fmt.Printf("Error reading from server: %v\n", err)
				return
			}
		}
		if data == "logged out" {
			fmt.Println("Log out successful")
		}
		fmt.Println(strings.ReplaceAll(data, name, "you"))
		fmt.Println("What do you want to do?")
	}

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
		//do setup as tcp
		if tcpconn, ok := conn.(*net.TCPConn); ok {
			tcpconn.SetKeepAlive(true)
			tcpconn.SetKeepAlivePeriod(5 * time.Minute)
		}
		fmt.Println("What is your character's name?")
		fmt.Scanln(&command)
		name := strings.Clone(command)
		go receiver(name, conn)

		_, err = conn.Write([]byte(AppendMessage(fmt.Sprintf("%s:login\n", name))))
		if err != nil {
			fmt.Println("Error logging into server")
			return
		}
		reader := bufio.NewReader(os.Stdin)
		for active {
			command, err = reader.ReadString('\n')
			if err != nil {
				fmt.Printf("Client error reading input: %v\n", err)
			}
			var cmd = fmt.Sprintf("%s:%s", name, AppendMessage(command))
			_, err = conn.Write([]byte(cmd))
			if command == "quit" {
				fmt.Printf("Exiting")
				active = false
				conn.Close()
			}

		}
	}
}
