package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
)

type Message struct {
	to   string
	text string
}

var (
	users    = make(map[string]net.Conn)
	mu       sync.Mutex
	messages = make(chan Message)
)

func main() {
	port := "9000"
	if len(os.Args) > 1 {
		port = os.Args[1]
	}

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Println("Could not start server:", err)
		return
	}
	fmt.Println("Chat server running on port", port)

	go deliverMessages()

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go handleClient(conn)
	}
}

func deliverMessages() {
	for msg := range messages {
		mu.Lock()
		for name, conn := range users {
			if msg.to == "" || msg.to == name {
				fmt.Fprintln(conn, msg.text)
			}
		}
		mu.Unlock()
	}
}

func addUser(name string, conn net.Conn) bool {
	mu.Lock()
	defer mu.Unlock()
	_, taken := users[name]
	if name == "" || strings.Contains(name, " ") || taken {
		return false
	}
	users[name] = conn
	return true
}

func userExists(name string) bool {
	mu.Lock()
	defer mu.Unlock()
	_, found := users[name]
	return found
}

func userNames() []string {
	mu.Lock()
	defer mu.Unlock()
	var names []string
	for name := range users {
		names = append(names, name)
	}
	return names
}

func handleClient(conn net.Conn) {
	defer conn.Close()
	scanner := bufio.NewScanner(conn)

	var name string
	for {
		fmt.Fprint(conn, "Enter your username: ")
		if !scanner.Scan() {
			return
		}
		name = strings.TrimSpace(scanner.Text())
		if addUser(name, conn) {
			break
		}
		fmt.Fprintln(conn, "Name is empty, has spaces, or is already taken.")
	}

	messages <- Message{"", "*** " + name + " joined the chat ***"}

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "/quit" {
			fmt.Fprintln(conn, "Goodbye!")
			break
		} else if line == "/users" {
			messages <- Message{name, "Online: " + strings.Join(userNames(), ", ")}
		} else if strings.HasPrefix(line, "/msg ") {
			parts := strings.SplitN(line, " ", 3) // "/msg", username, message
			if len(parts) < 3 {
				messages <- Message{name, "Usage: /msg username message"}
			} else if !userExists(parts[1]) {
				messages <- Message{name, "No such user: " + parts[1]}
			} else {
				messages <- Message{parts[1], "[private from " + name + "] " + parts[2]}
				messages <- Message{name, "[private to " + parts[1] + "] " + parts[2]}
			}
		} else if strings.HasPrefix(line, "/") {
			messages <- Message{name, "Unknown command"}
		} else if line != "" {
			messages <- Message{"", "[" + name + "] " + line}
		}
	}

	mu.Lock()
	delete(users, name)
	mu.Unlock()
	messages <- Message{"", "*** " + name + " left the chat ***"}
}
