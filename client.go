package main

import (
	"bufio"
	"fmt"
	"net/rpc"
	"os"
	"strings"
)

func main() {
	for {
		client, err := rpc.Dial("tcp", "localhost:1234")
		if err != nil {
			fmt.Println("Error connecting to server:", err)
			fmt.Println("Retrying in 2 seconds...")
			continue
		}

		reader := bufio.NewReader(os.Stdin)
		fmt.Println("Connected to chat! Type your messages below:")
		for {
			fmt.Print("> ")
			text, _ := reader.ReadString('\n')
			text = strings.TrimSpace(text)
			if text == "exit" {
				fmt.Println("Exiting chat...")
				return
			}

			var history []string
			err = client.Call("ChatService.SendMessage", text, &history)
			if err != nil {
				fmt.Println("Error sending message:", err)
				break
			}

			fmt.Println("\n--- Chat History ---")
			for _, msg := range history {
				fmt.Println(msg)
			}
			fmt.Println("--------------------")
		}

		client.Close()
	}
}
