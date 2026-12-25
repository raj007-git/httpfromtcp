package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func main() {
	file, err := os.Open("messages.txt")
	if err != nil {
		log.Fatal(err)
	}

	for line := range getLinesChannel(file){
		fmt.Printf("read: %s\n", line)
	}
	
}

func getLinesChannel(f io.ReadCloser) <-chan string {
	ch := make(chan string)
	
    go func(){
		
		defer f.Close()
	    defer close(ch)
		
        buf := make([]byte, 8)
	    current := ""

	for {
		n, err := f.Read(buf)
		if n > 0 {
			parts := strings.Split(string(buf[:n]), "\n")

			for _, part := range parts[:len(parts)-1] {
				ch<-current+part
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
		ch<-current
	}


	}()
	

	return ch
}