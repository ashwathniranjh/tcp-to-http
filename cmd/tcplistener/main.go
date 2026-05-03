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
		str := ""
		for {
			data := make([]byte, 8)
			n, err := f.Read(data)
			if err != nil {
				break
			}
			data = data[:n]
			for {
				if i := bytes.IndexByte(data, '\n'); i != -1 {
					str += string(data[:i])
					out <- str
					str = ""
					data = data[i+1:]
				} else {
					str += string(data)
					break
				}
			}
		}
		if len(str) != 0 {
			out <- str
		}
	}()
	return out
}

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatal("error", "error", err)
	}

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal("error", "error", err)
		}
		//basically same as reading from a file, instead of passing a file io reader, we are passing a conn to be read from 8 bytes at a time
		//difference b/w file and conn - we get to determine how much read from file, conn gives us data(no control over whats/how much received)
		for line := range getLinesChannel(conn) {
			fmt.Printf("read: %s\n", line)
		}
	}
}
