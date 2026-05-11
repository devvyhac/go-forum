package main

import (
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
	defer client.Terminate()
	for data := range client.send {
		client.conn.Write(data)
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
			hub.registry[client] = true

		case client := <-hub.unregister:
			if _, ok := hub.registry[client]; ok {
				close(client.send)
				delete(hub.registry, client)
			}

		case data := <-hub.broadcast:
			for client := range hub.registry {
				select {
				case client.send <- data:

				default:
					go func(client *Client, data []byte) {
						select {
						case client.send <- data:
						case <-time.After(time.Second * 5):
							client.conn.Write([]byte("Timeout, client buffer full! please reconnect."))
						}
					}(client, data)

					client.Terminate()
				}
			}
		}
	}
}