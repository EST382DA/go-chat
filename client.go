package main

import (
	"fmt"
	"io"
	"net"
	"os"
)

func main() {
	address := "localhost:9000"
	if len(os.Args) > 1 {
		address = os.Args[1]
	}

	conn, err := net.Dial("tcp", address)
	if err != nil {
		fmt.Println("Could not connect:", err)
		return
	}
	defer conn.Close()

	done := make(chan bool)

	go func() {
		io.Copy(os.Stdout, conn)
		done <- true
	}()

	go func() {
		io.Copy(conn, os.Stdin)
		conn.Close()
	}()

	<-done
	fmt.Println("Disconnected.")
}
