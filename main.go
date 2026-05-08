package main

import (
	"bufio"
	"crypto/tls"
	"log"
	"net"
	"sync"
	"time"
)

type User struct {
	id   int
	name string
}

type Client struct {
	User
	send chan []byte
	conn net.Conn
	hub  *Hub
	once sync.Once
}

type Handshake struct {
	Username string `json:"username"`
	Version  string `json:"version"` // To ensure client/server compatibility
}

func (client *Client) ReadPump() {
	defer client.Terminate()
	reader := bufio.NewReader(client.conn)

	for {
		line, err := reader.ReadString('\n')

		if err != nil {
			log.Println(err)
			client.Terminate()
			break
		}

		client.hub.broadcast <- []byte(line)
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

type Hub struct {
	registry   map[*Client]bool
	register   chan *Client
	broadcast  chan []byte
	unregister chan *Client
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

func main() {
	hub := Hub{
		registry:   make(map[*Client]bool),
		register:   make(chan *Client),
		broadcast:  make(chan []byte),
		unregister: make(chan *Client),
	}

	go hub.Run()

	cert, err := tls.LoadX509KeyPair("cert.pem", "key.pem")
	if err != nil {
		log.Fatal("Unable to start secure connection!")
	}

	config := &tls.Config{Certificates: []tls.Certificate{cert}}

	listener, err := tls.Listen("tcp", ":443", config)

	if err != nil {
		log.Fatal(err)
	}

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println(err)
			continue
		}

		client := &Client{
			send: make(chan []byte, 1024),
			conn: conn,
			hub:  &hub,
		}

		hub.register <- client

		go client.ReadPump()
		go client.WritePump()
	}
}
