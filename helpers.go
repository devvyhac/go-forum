package main

import (
	"bufio"
	"encoding/json"
	"fmt"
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

func PromptClient(reader *bufio.Reader, conn net.Conn, hub *Hub, prompt string) string {
	for {
		Respond("prompt", prompt, conn)

		input, err := reader.ReadString('\n')
		if err != nil {
			return ""
		}

		name := strings.TrimSpace(input)

		// Validation gate: loop continues if name is invalid or empty
		if name == "" || ValidataUsername(name, hub) {
			prompt = "Username taken, enter another one: "
			continue
		} else if len(name) > 15 {
			prompt = "Username too long, enter another one: "
			continue
		}

		return name
	}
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

	reader := bufio.NewReader(conn)
	name := PromptClient(reader, conn, hub, "Please enter a username: ")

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

	message := fmt.Sprintf("%s joined the chat. 😊\n", client.info.name)
	Respond("auth_success", message, client.conn)
	fmt.Print(message)
	hub.broadcast <- []byte(message)
}

func Respond(responseType, message string, conn net.Conn) {
	data := Handshake{Message: message, Type: responseType}

	handshake, err := json.Marshal(data)
	if err != nil {
		return
	}

	payload := append(handshake, '\n')
	if _, err := conn.Write(payload); err != nil {
		return
	}
}
