package main

import (
	"fmt"
	"log"
	"net"

	"github.com/EfoJensen/http_go/internal/request"
)

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatal("error", err)
	}

	for {
		// Here, conn implements both the Reader and Writer interfaces and via Golang's
		// implicit design, we can treat it as a Reader and as a Writer
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal("error: ", err)
		}

		r, err := request.RequestFromReader(conn)
		if err != nil {
			log.Fatal("err: ", err)
		}

		fmt.Printf("Request line:\n")
		fmt.Printf("- Method: %s\n", r.RequestLine.Method)
		fmt.Printf("- Target: %s:\n", r.RequestLine.RequestTarget)
		fmt.Printf("- Version: %s\n", r.RequestLine.HttpVersion)
		fmt.Printf("Headers:\n")
		r.Headers.ForEach(func (n, v string) {
			fmt.Printf("- %s: %s\n", n, v)
		})
		fmt.Printf("Body:\n")
		fmt.Printf("%s\n", r.Body)
	}
}
