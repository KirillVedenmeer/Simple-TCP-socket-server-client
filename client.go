package main

import (
	"net"
	"io"
	"fmt"
)

func main() {
	conn,_ := net.Dial("tcp", "localhost:8080")
	defer conn.Close()
	response,_ := io.ReadAll(conn)
	if string(response) == "OK\n" {
		fmt.Println("Server answer is correct")
	} else {
		fmt.Println("Server answer is incorrect")
	}
}
// Добавил комментарий, чтобы файл было виднео в file changes