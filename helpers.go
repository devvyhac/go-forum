package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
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

func VerifyJoinCode(reader *bufio.Reader, conn net.Conn, hub *Hub, prompt string) error {
	trialCount := 4
	for {
		trialCount--
		Respond("prompt", prompt, conn)
		var code string
		input, err := reader.ReadString('\n')
		if err != nil {
			return err
		}

		if trialCount == 0 {
			return errors.New("Wrong code entered 4 times, quiting!")
		}

		code = strings.TrimSpace(input)
		if hub.chatType.joinCode == code {
			return nil
		}

		prompt = fmt.Sprintf("Wrong code! try again, (%d) trials left: ", trialCount)
	}
}

func HandleHandshake(conn net.Conn, hub *Hub) {

	reader := bufio.NewReader(conn)
	name := PromptClient(reader, conn, hub, "Please enter a username: ")

	if name == "" {
		return
	}

	if hub.chatType.private {
		if err := VerifyJoinCode(reader, conn, hub, "Enter private chat code: "); err != nil {
			conn.Write([]byte(fmt.Sprintf("%v\n", err)))
			conn.Close()
			return
		}
	}

	user := User{id: rand.IntN(1000), name: name}

	client := &Client{
		info:   user,
		send:   make(chan []byte, 1024),
		reader: reader,
		conn:   conn,
		hub:    hub,
	}

	go client.ReadPump()
	go client.WritePump()

	message := fmt.Sprintf("%s joined the chat. 🥳\n", client.info.name)
	Respond("auth_success", message, client.conn)

	hub.register <- client

	time.Sleep(time.Millisecond * 500)

	hub.SendAll(message)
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

func FormatData(Type, Sender, Content string) []byte {
	strippedLine := strings.TrimSpace(Content)
	data, marshalError := json.Marshal(Message{Type: Type, Sender: Sender, Content: strippedLine, Time: time.Now()})
	if marshalError != nil {
		log.Println("Unable to parse message!")
		return nil
	}

	return data
}
