package main

import (
	"log"
	"net"
)

type User struct {
	id   int
	name string
}

type Client struct {
	send chan []byte
	conn *net.Conn
	hub  *Hub
}

func (c *Client) ReadPump() {

}

func (c *Client) WritePump() {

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
					close(client.send)
					delete(hub.registry, client)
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

	listener, err := net.Listen("tcp", ":8000")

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
			conn: &conn,
			hub:  &hub,
		}

		hub.register <- client

		go client.ReadPump()
		go client.WritePump()
	}
}
