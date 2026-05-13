package main

import (
	"bufio"
	"encoding/json"
	"fmt"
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
			break
		}

		strippedLine := strings.TrimSpace(line)
		if strippedLine == "" {
			continue
		}

		data, marshalError := json.Marshal(Message{Type: "chat", Sender: client.info.name, Content: strippedLine, Time: time.Now()})
		if marshalError != nil {
			log.Println("Unable to parse client message!")
			continue
		}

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

	// var item Message
	// err := json.Unmarshal(data, &item)

	// if err != nil {
	// 	fmt.Println(err)
	// }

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

func (hub *Hub) Run() {
	for {
		select {
		case client := <-hub.register:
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
