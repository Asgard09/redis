package main

import (
	"log"
	"net"
	"time"
)

func handleConnection(con net.Conn) {
	buff := make([]byte, 1000)
	con.Read(buff)
	time.Sleep(2 * time.Second)
	con.Write([]byte("HTTP/1.1 200 OK\r\n\r\nHello World\r\n"))
	con.Close()
}
func main() {
	listener, err:= net.Listen("tcp", ":3000")

	if err != nil {
		log.Fatal(err)
	}

	conn, err := listener.Accept()
	if err != nil {
		log.Fatal(err)
	}

	handleConnection(conn)
}	