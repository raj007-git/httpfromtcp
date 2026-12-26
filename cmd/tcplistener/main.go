package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
)

func main() {
	// NEW: start listening on port 42069
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()


	for { // keep serving, one connection after another
		// NEW: wait here until someone connects
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal(err)
		}

		fmt.Println("A Connection Has Been Accepted")
		
		for line := range getLinesChannel(conn) {
			fmt.Println(line)
		}


		fmt.Println("The Connection Is Closed")
	}
}

func getLinesChannel(f io.ReadCloser) <-chan string {
	ch := make(chan string)

	go func() {
		defer f.Close()
		defer close(ch)

		buf := make([]byte, 8)
		current := ""

		for {
			n, err := f.Read(buf)
			if n > 0 {
				parts := strings.Split(string(buf[:n]), "\n")
				for _, part := range parts[:len(parts)-1] {
					ch <- current + part
					current = ""
				}
				current += parts[len(parts)-1]
			}
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				log.Fatal(err)
			}
		}

		if current != "" {
			ch <- current
		}
	}()

	return ch
}