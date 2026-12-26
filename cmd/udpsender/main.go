package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	// turn "localhost:42069" into a UDP address
	addr, err := net.ResolveUDPAddr("udp", "localhost:42069")
	if err != nil {
		log.Fatal(err)
	}

	// prepare to send to that address
	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	// read what you type on the keyboard
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print(">")

		// wait until you press Enter
		line, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal(err)
		}

		// send the line
		_, err = conn.Write([]byte(line))
		if err != nil {
			log.Println(err) // report it, but keep running
		}
	}
}