package main

import (
	"bufio"
	"encoding/json"
	"log"
	"math/rand/v2"
	"net"
	"strings"
	"time"
)

func ValidataUsername(username string, hub *Hub) bool {
	req := JoinRequest{Name: username, Response: make(chan bool, 1)}
	hub.joinQueue <- req

	exist := <-req.Response
	return exist
}

func PromptClient(input *bufio.Scanner, conn net.Conn, prompt string) string {
	var name string
	conn.Write([]byte(prompt))

	if input.Scan() {
		name = input.Text()
		return strings.TrimSpace(name)
	}

	return ""
}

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

	scanner := bufio.NewScanner(conn)
	name := PromptClient(scanner, conn, "Please enter a username: ")

	for name == "" || ValidataUsername(name, hub) {
		name = PromptClient(scanner, conn, "Username taken, enter a new username: ")
	}

	user := User{id: rand.IntN(1000), name: name}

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
