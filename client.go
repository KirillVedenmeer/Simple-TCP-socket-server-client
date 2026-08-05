package main

import (
	"net"
	"io"
	"fmt"
	"os"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("Connection to server ERROR", err)
		os.Exit(1)
	}
	defer conn.Close()

	response,err := io.ReadAll(conn)
	if err != nil {
		fmt.Println("Resonse read ERROR", err)
		os.Exit(1)
	}
	if string(response) == "OK\n" {
		fmt.Println("Server answer is correct")
	} else {
		fmt.Println("Server answer is incorrect")
	}
}
// Добавил комментарий, чтобы файл было виднео в file changes