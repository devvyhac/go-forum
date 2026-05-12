package main

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {

	cert, err := os.ReadFile("cert.pem")
	if err != nil {
		log.Fatalf("Certificate Error: %s", err)
	}

	rootCAs := x509.NewCertPool()

	if ok := rootCAs.AppendCertsFromPEM(cert); !ok {
		log.Fatal("Failed to append Certificate to pool!")
	}

	config := &tls.Config{
		RootCAs:    rootCAs,
		ServerName: "l2e-forum.local",
	}

	conn, err := tls.Dial("tcp", "l2e-forum.local:443", config)

	if err != nil {
		log.Fatal("Unable to establish secure connection!")
	}

	defer conn.Close()

	fmt.Println("Connected to Server!")

	netReader := bufio.NewReader(conn)
	prompt, err := netReader.ReadString('\n')

	if err != nil {
		log.Fatalf("Handshake Failed, server disconnected!: %s", err)
	}

	var username string

	fmt.Print(strings.TrimSuffix(prompt, "\n"))
	fmt.Scan(&username)

	conn.Write([]byte(username + "\n"))

	greetings, err := netReader.ReadString('\n')

	if err != nil {
		log.Fatalf("Connection Failed!: %s", err)
	}

	fmt.Print(greetings)
}
