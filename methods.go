package main

import (
	"bufio"
	"fmt"
	"log"
	"strings"
	"time"
)

func (client *Client) ReadPump() {
	defer client.Terminate()

	for {
		line, err := client.reader.ReadString('\n')

		if err != nil && strings.TrimSpace(client.info.name) != "" {
			event := fmt.Sprintf("%s left the chat. 🤬\n", client.info.name)
			client.hub.SendAll(event)
			break
		}

		strippedLine := strings.TrimSpace(line)
		if strippedLine == "" {
			continue
		}

		switch strippedLine {
		case "/users":
			var data []string
			for name, _ := range client.hub.registry {
				data = append(data, name)
			}

			result := ""

			for i, name := range data {
				result += name
				if i != len(data)-1 {
					result += ", "
				}
			}

			result = "Active Users ~ " + result

			client.send <- FormatData("command", "Hub", result)
			continue

		case "/help", "/info":

			result := "Command List ~ /help, /users, /exit. more coming soon."

			client.send <- FormatData("command", "Hub", result)
			continue
		}

		data := FormatData("chat", client.info.name, strippedLine)

		select {
		case client.hub.broadcast <- data:
		case <-time.After(time.Millisecond * 500):
			log.Printf("Network congested: Dropped message from %s", client.info.name)
		}
	}
}

func (client *Client) WritePump() {
	writer := bufio.NewWriter(client.conn)
	defer client.Terminate()

	for msg := range client.send {

		// 1. Write to buffer
		msg = append(msg, '\n')
		if _, err := writer.Write(msg); err != nil {
			fmt.Println(err)
			return
		}

		n := len(client.send)

		for i := 0; i < n; i++ {
			extra := <-client.send
			extra = append(extra, '\n')
			if _, err := writer.Write(extra); err != nil {
				return
			}
		}

		// 2. Immediate Flush for real-time feel
		if err := writer.Flush(); err != nil {
			return
		}
	}
}

func (client *Client) Terminate() {
	client.once.Do(func() {
		client.hub.unregister <- client
		client.conn.Close()
	})
}

func (hub *Hub) SendAll(msg string) {
	data := FormatData("event", "Hub", msg)

	for name, cl := range hub.registry {
		select {
		case cl.send <- data:
		default:
			log.Printf("Dropping message for %s", name)
		}
	}
}

func (hub *Hub) Run() {
	for {
		select {
		case client := <-hub.register:
			if strings.TrimSpace(client.info.name) == "" {
				continue
			}
			hub.registry[client.info.name] = client

		case client := <-hub.unregister:
			if _, ok := hub.registry[client.info.name]; ok {
				close(client.send)
				delete(hub.registry, client.info.name)
			}
		case request := <-hub.joinQueue:
			_, exists := hub.registry[request.Name]

			select {
			case request.Response <- exists:
			default:
				log.Println("Handshake requester vanished, dropping response.")
			}

		case data := <-hub.broadcast:

			for name, client := range hub.registry {
				select {
				case client.send <- data:

				default:
					log.Printf("Dropping message for %s: buffer full", name)
					close(client.send)
					delete(hub.registry, name)
				}
			}
		}
	}
}
