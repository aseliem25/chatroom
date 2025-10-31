package main

import (
	"fmt"
	"net"
	"net/rpc"
	"sync"
)

// ChatService provides methods for chatting
type ChatService struct {
	mu       sync.Mutex
	messages []string
}

// SendMessage adds a new message and returns all messages
func (c *ChatService) SendMessage(msg string, reply *[]string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.messages = append(c.messages, msg)
	*reply = append([]string(nil), c.messages...) // return copy of messages
	return nil
}

// GetMessages returns all messages
func (c *ChatService) GetMessages(dummy int, reply *[]string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	*reply = append([]string(nil), c.messages...)
	return nil
}

func main() {
	chatService := new(ChatService)
	rpc.Register(chatService)

	listener, err := net.Listen("tcp", ":1234")
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}
	defer listener.Close()

	fmt.Println("Chat server is running on port 1234...")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Connection error:", err)
			continue
		}
		go rpc.ServeConn(conn)
	}
}
