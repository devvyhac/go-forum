package main

import (
	"bufio"
	"math/rand/v2"
	"net"
	"strings"
)

func ValidataUsername(username string, hub *Hub) bool {
	req := JoinRequest{Name: username, Response: make(chan bool, 1)}
	hub.joinQueue <- req

	exist := <-req.Response
	return exist
}

func PromptClient(reader *bufio.Reader, conn net.Conn, prompt string) string {
	var name string
	conn.Write([]byte(prompt + "\n"))

	name, err := reader.ReadString('\n')

	if err != nil {
		return ""
	}

	return strings.TrimSpace(name)
}

func HandleHandshake(conn net.Conn, hub *Hub) {

	// conn.SetDeadline(time.Now().Add(time.Second * 5))

	// var handshake Handshake

	// if err := json.NewDecoder(reader).Decode(&handshake); err != nil {
	// 	log.Printf("Handshake Failed: %v", err)
	// 	conn.Close()
	// 	return
	// }

	// conn.SetDeadline(time.Time{})

	// fmt.Printf("Conn details: %+v\n", conn)

	reader := bufio.NewReader(conn)
	name := PromptClient(reader, conn, "Please enter a username: ")

	for name == "" || ValidataUsername(name, hub) {
		name = PromptClient(reader, conn, "Username taken, enter a new username: ")
	}

	user := User{id: rand.IntN(1000), name: name}

	client := &Client{
		info:   user,
		send:   make(chan []byte, 1024),
		reader: reader,
		conn:   conn,
		hub:    hub,
	}

	hub.register <- client

	go client.ReadPump()
	go client.WritePump()

	conn.Write([]byte("Welcome to the Hub.\n"))
}
