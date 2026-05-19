package main

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"log"
	"os"
	"strings"
)

func HubHelper() {
	input := bufio.NewReader(os.Stdin)
	fmt.Printf("Enter 6 characters code for private chat, (leave empty for public): ")
	code, _ := input.ReadString('\n')
	code = strings.TrimSpace(code)
	chatType := &ChatType{}

	if code != "" {
		chatType.joinCode = code
		chatType.private = true
	}

	hub := Hub{
		registry:   make(map[string]*Client, 100),
		register:   make(chan *Client, 100),
		broadcast:  make(chan []byte, 4096),
		unregister: make(chan *Client, 100),
		joinQueue:  make(chan JoinRequest, 100),
		chatType:   chatType,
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

	go HubCommand(&hub, input)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println(err)
			continue
		}

		go HandleHandshake(conn, &hub)
	}
}
