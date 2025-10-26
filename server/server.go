package main

import (
	"fmt"
	"net"
	"os"
)

func main() {
	listener, err := net.Listen("tcp", "localhost:8000")
	if err != nil {
		fmt.Println("Error listening:", err)
		return
	}
	defer listener.Close()

	fmt.Println("Server listening on localhost:8000")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection:", err)
			continue
		}

		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	fmt.Println("Connected to client:", conn.RemoteAddr())

	done := make(chan bool)

	go func() {
		buffer := make([]byte, 1024)
		for {
			n, err := conn.Read(buffer)
			if err != nil {
				fmt.Println("Client disconnected:", err)
				done <- true
				return
			}
			fmt.Println("Client says:", string(buffer[:n]))
		}
	}()

	go func() {
		buffer := make([]byte, 1024)
		for {
			n, err := os.Stdin.Read(buffer)
			if err != nil {
				fmt.Println("Error reading stdin:", err)
				done <- true
				return
			}
			_, err = conn.Write(buffer[:n])
			if err != nil {
				fmt.Println("Error sending to client:", err)
				done <- true
				return
			}
		}
	}()

	<-done
	fmt.Println("Connection closed for client:", conn.RemoteAddr())
}
