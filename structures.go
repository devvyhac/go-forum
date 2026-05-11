package main

import (
	"bufio"
	"net"
	"sync"
	"time"
)

type User struct {
	id   int
	name string
}


type Hub struct {
	registry   map[*Client]bool
	register   chan *Client
	broadcast  chan []byte
	unregister chan *Client
}

type Client struct {
	user User
	send chan []byte
	conn net.Conn
	reader *bufio.Reader
	hub  *Hub
	once sync.Once
}

type Handshake struct {
	Username string `json:"username"`
	Version  string `json:"version"` // To ensure client/server compatibility
}

type Message struct {
	Type string
	Sender string
	Content string
	Time time.Time
}