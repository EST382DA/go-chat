# Go Chat Application

A simple chat app using TCP. One server, many clients.

## Features

- Server handles multiple clients at the same time
- Keeps a list of connected users and announces when someone joins or leaves
- Public messages are sent to everyone
- Private messages with `/msg username message`
- Messages show up in real time
- Users can quit gracefully with `/quit`
- Uses goroutines, channels and mutexes

## Setup

1. Install Go
2. Put `server.go` and `client.go` in the same folder.

## Run

Open one terminal for the server:

```
go run server.go
```

Open a new terminal for each user:

```
go run client.go
```

Type a username, then start chatting.

## Commands

| Command                 | What it does              |
|-------------------------|---------------------------|
| `hello`                 | Message to everyone       |
| `/msg alice hi there`   | Private message to alice  |
| `/users`                | Show who is online        |
| `/quit`                 | Leave the chat            |
