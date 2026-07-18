package main

import(
	"net"
)

func main(){
	listener,_ := net.Listen("tcp", ":8080")
	for {
	conn, _ := listener.Accept()
	conn.Write([]byte("OK\n"))
	conn.Close()
	}
	listener.Close()
}
// Добавил комментарий, чтобы файл было виднео в file changes