package main

import (
	"bufio"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"net"
	"time"
)

func HandleHandshake(conn net.Conn, hub *Hub) {
	reader := bufio.NewReader(conn)
	conn.SetDeadline(time.Now().Add(time.Second * 5))

	var handshake Handshake

	if err := json.NewDecoder(reader).Decode(&handshake); err != nil {
		log.Printf("Handshake Failed: %v", err)
		conn.Close()
		return
	}

	conn.SetDeadline(time.Time{})

	user := User{id: rand.IntN(1000), name: handshake.Username}

	client := &Client{
		user:   user,
		send:   make(chan []byte, 1024),
		reader: reader,
		conn:   conn,
		hub:    hub,
	}

	hub.register <- client

	go client.ReadPump()
	go client.WritePump()

}

func main() {
	hub := Hub{
		registry:   make(map[string]*Client),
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

	fmt.Println("Listening to incoming connections...")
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

		go HandleHandshake(conn, &hub)
	}
}
