package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
)

func main() {
	f, err := os.Open("messages.txt")
	if err != nil {
		log.Fatal("error", err)
	}

	line := ""
	data := make([]byte, 8)
	for {
		chunk, err := f.Read(data)
		if chunk == 0 || err != nil {
			break
		}

		data = data[:chunk]
		if i := bytes.IndexByte(data, '\n'); i != -1 {
			line += string(data[:i])
			data = data[i + 1:]
			fmt.Printf("read: %s\n", line)
			line = ""
		}
		line += string(data)

		// pos := bytes.IndexByte(data, '\n')
		// if pos == -1 {
		// 	line += string(data[:chunk])
		// 	continue
		// }
		// fmt.Printf("read: %s\n", line)
		// line = ""
	}
	if len(line) != 0 {
		fmt.Printf("read: %s\n", line)
	}
}