package main

import(
	"net"
	"fmt"
	"os"
)

func main(){
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("Server start ERROR", err)
		os.Exit(1)
	}
	defer listener.Close()

	for {

	conn, err := listener.Accept()
	if err != nil{
		fmt.Println("Client connection ERROR", err)
		os.Exit(1)
	}

	conn.Write([]byte("OK\n"))
	conn.Close()
	}
}
// Добавил комментарий, чтобы файл было виднео в file changes