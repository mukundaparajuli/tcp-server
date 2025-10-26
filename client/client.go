package main

import (
	"fmt"
	"net"
	"os"
)

func main() {
	dialer, err := net.Dial("tcp", "localhost:8000")
	if err != nil {
		fmt.Printf("Error occured while dialing the connection")
		return
	}

	done := make(chan bool)

	// send msg to the server
	go func() {
		buffer := make([]byte, 1024)
		for {
			println(">")
			n, _ := os.Stdin.Read(buffer)
			input := buffer[:n]

			_, err := dialer.Write(input)
			if err != nil {
				fmt.Printf("error while writing to the server: %s", err)
				break
			}

			n, err = dialer.Read(buffer)
			if err != nil {
				fmt.Printf("error while reading from the server: %s", err)
			}

		}
	}()

	// listen to the server
	go func() {
		buffer := make([]byte, 1024)

		for {
			n, err := dialer.Read(buffer)
			if err != nil {
				fmt.Printf("Error while reading from the server")
				done <- true
				return
			}

			fmt.Println("Server says: ", string(buffer[:n]))

		}
	}()
}
