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

type JoinRequest struct {
	Name     string
	Response chan bool
}

type ChatType struct {
	joinCode string
	private  bool
}

type Hub struct {
	registry   map[string]*Client
	register   chan *Client
	broadcast  chan []byte
	unregister chan *Client
	joinQueue  chan JoinRequest
	chatType   *ChatType
}

type Client struct {
	info    User
	send    chan []byte
	conn    net.Conn
	scanner *bufio.Scanner
	reader  *bufio.Reader
	hub     *Hub
	once    sync.Once
}

type Handshake struct {
	Type    string
	Status  string
	Message string
}

type Message struct {
	Type    string
	Sender  string
	Content string
	Time    time.Time
}
