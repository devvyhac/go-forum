package main

import (
	"crypto/tls"
	"log"
)

func ClientHelper() {
	config := &tls.Config{}
	conn, err := tls.Dial("tcp", "l2e-forum.local", config)

	if err != nil {
		log.Fatal("Unable to establish secure connection!")
	}

	
}
