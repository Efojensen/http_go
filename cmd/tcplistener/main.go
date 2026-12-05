package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
)

func getLinesChannel(f io.ReadCloser) <-chan string {
	out := make(chan string, 1)

	go func() {
		defer f.Close()
		defer close(out)

		line := ""
		data := make([]byte, 8)
		for {
			n, err := f.Read(data)
			if n == 0 || err != nil {
				break
			}

			chunk := data[:n]

			if i := bytes.IndexByte(chunk, '\n'); i != -1 {
				line += string(chunk[:i])
				chunk = chunk[i+1:]
				out <- line
				line = ""
			}
			line += string(chunk)
		}
		if len(line) != 0 {
			out <- line
		}

	}()

	return out
}

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatal("error", err)
	}

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal("error: ", err)
		}
		for line := range getLinesChannel(conn) {
			fmt.Printf("read: %s\n", line)
		}
	}
}
