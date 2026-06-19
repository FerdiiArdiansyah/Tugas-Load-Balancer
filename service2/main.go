package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"
)

const (
	serverID = "2"
	httpPort = "80"
	tcpPort  = "9002"
)

func main() {
	go startTCPServer()
	startHTTPServer()
}

func startHTTPServer() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"server_id": serverID,
			"method":    r.Method,
			"path":      r.URL.Path,
			"remote":    r.RemoteAddr,
			"timestamp": time.Now().Format(time.RFC3339),
		})
		log.Printf("[HTTP Server %s] %s %s from %s", serverID, r.Method, r.URL.Path, r.RemoteAddr)
	})

	log.Printf("[HTTP Server %s] Listening on :%s", serverID, httpPort)
	log.Fatal(http.ListenAndServe(":"+httpPort, nil))
}

func startTCPServer() {
	ln, err := net.Listen("tcp", ":"+tcpPort)
	if err != nil {
		log.Fatalf("[TCP Server %s] Failed to listen: %v", serverID, err)
	}
	log.Printf("[TCP Server %s] Listening on :%s", serverID, tcpPort)

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go handleTCP(conn)
	}
}

func handleTCP(conn net.Conn) {
	defer conn.Close()
	conn.Write([]byte(fmt.Sprintf("[TCP Server %s] Connected\n", serverID)))

	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		return
	}
	msg := string(buf[:n])
	conn.Write([]byte(fmt.Sprintf("[TCP Server %s] Echo: %s", serverID, msg)))
	log.Printf("[TCP Server %s] Received: %s", serverID, msg)
}
