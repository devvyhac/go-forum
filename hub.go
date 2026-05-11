package main

import (
	"crypto/tls"
	"fmt"
	"log"
)

func HubHelper() {
	hub := Hub{
		registry:   make(map[string]*Client),
		register:   make(chan *Client),
		broadcast:  make(chan []byte),
		unregister: make(chan *Client),
		joinQueue:  make(chan JoinRequest),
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
