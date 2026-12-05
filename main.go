package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	f, err := os.Open("messages.txt")
	if err != nil {
		log.Fatal("error", err)
	}

	data := make([]byte, 8)
	for {
		chunk, err := f.Read(data)
		if chunk == 0 || err != nil {
			break
		}
		fmt.Printf("read: %s\n", string(data[:chunk]))
	}
}