package main

import (
	"fmt"
	"net"
	"os"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:8000")
	if err != nil {
		fmt.Println("Error while connecting:", err)
		return
	}
	defer conn.Close()

	done := make(chan bool)

	go func() {
		buffer := make([]byte, 1024)
		for {
			fmt.Print("> ")
			n, _ := os.Stdin.Read(buffer)
			if n == 0 {
				continue
			}
			_, err := conn.Write(buffer[:n])
			if err != nil {
				fmt.Println("Error writing to server:", err)
				done <- true
				return
			}
		}
	}()

	go func() {
		buffer := make([]byte, 1024)
		for {
			n, err := conn.Read(buffer)
			if err != nil {
				fmt.Println("Server disconnected:", err)
				done <- true
				return
			}
			fmt.Println("\nServer says:", string(buffer[:n]))
			fmt.Print("> ")
		}
	}()

	<-done
}
