package main

import (
	"bufio"
	"encoding/json"
	"log"
	"strings"
	"time"
)

func (client *Client) ReadPump() {
	defer client.Terminate()

	for {
		line, err := client.reader.ReadString('\n')

		if err != nil {
			log.Println(err)
			client.Terminate()
			break
		}

		strippedLine := strings.TrimSpace(line)
		if strippedLine == "" {
			continue
		}

		data, marshalError := json.Marshal(Message{Type: "chat", Sender: client.user.name, Content: strippedLine, Time: time.Now()})
		if marshalError != nil {
			log.Println("Unable to parse client message!")
			continue
		}
		client.hub.broadcast <- data
	}
}

func (client *Client) WritePump() {
	writer := bufio.NewWriter(client.conn)
	defer client.Terminate()

	for msg := range client.send {
		// 1. Write to buffer
		if _, err := writer.Write(msg); err != nil {
			return
		}

		n := len(client.send)

		for i := 0; i < n; i++ {
			extra := <-client.send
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

func (hub *Hub) Run() {
	for {
		select {
		case client := <-hub.register:
			hub.registry[client.user.name] = client

		case client := <-hub.unregister:
			if _, ok := hub.registry[client.user.name]; ok {
				close(client.send)
				delete(hub.registry, client.user.name)
			}
		case request := <-hub.joinQueue:
			_, exists := hub.registry[request.Name]

			if exists {
				request.Response <- exists
			}

			request.Response <- !exists

		case data := <-hub.broadcast:
			for _, client := range hub.registry {
				select {
				case client.send <- data:

				default:
					// go func(client *Client, data []byte) {
					// 	select {
					// 	case client.send <- data:
					// 	case <-time.After(time.Second * 5):
					// 		client.conn.Write([]byte("Timeout, client buffer is full! please reconnect."))
					// 	}
					// }(client, data)

					client.Terminate()
				}
			}
		}
	}
}
