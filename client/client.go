package main

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"os"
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

	conn, err := tls.Dial("tcp", "l23-forum.local", config)

	if err != nil {
		log.Fatal("Unable to establish secure connection!")
	}

	defer conn.Close()

	fmt.Println("Connected to Server!")
}
