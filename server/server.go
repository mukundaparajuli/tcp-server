package main

import (
	"fmt"
	"net"
	"os"
)

func main() {
	listener, err := net.Listen("tcp", "localhost:8000")
	if err != nil {
		fmt.Printf("Error occured while listening to the network: %s", err)
		return
	}

	for {
		connection, err := listener.Accept()
		if err != nil {
			fmt.Printf("Error occured while accepting the connection")
			return
		}

		handleConnection(connection)
	}
}

func handleConnection(connection net.Conn) {
	fmt.Printf("Connected to the client: %s", connection.RemoteAddr())

	done := make(chan bool)

	// listen to the client
	go func() {
		buffer := make([]byte, 1024)

		for {
			data, err := connection.Read(buffer)
			if err != nil {
				fmt.Printf("error occured while reading the connection")
				break
			}

			fmt.Printf("Received: %s", string(buffer[:data]))

			connection.Write([]byte("Message received\n"))
			done <- true
		}
	}()

	// send message to the client
	go func() {
		buffer := make([]byte, 1024)

		for {
			n, err := os.Stdin.Read(buffer)
			if err != nil {
				fmt.Printf("Error while sending msg to the client")
				break
			}

			_, err = connection.Write(buffer[:n])
			if err != nil {
				fmt.Printf("Error while sending msg to the client")
			}

			done <- true
		}
	}()

	<-done

}
