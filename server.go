package main

import (
	"fmt"
	"io"
	"net"
	"sync"
	"time"
)

type Server struct {
    Ip string
	Port int
	OnlineMap map[string]*User
	MapLock sync.RWMutex
}

// create a new server
func NewServer(ip string, port int) *Server {
	server := &Server{
		Ip : ip,
		Port : port,
		OnlineMap : make(map[string]*User),
	}

	return server
}

func (server *Server) AddOnlineUser(user *User) {
	server.MapLock.Lock()
	defer server.MapLock.Unlock()
	server.OnlineMap[user.Name] = user
}

func (server *Server) Broadcast(user *User, msg string) {	
	msg = "[" + user.Addr + "]" + user.Name + ":" + msg
	server.MapLock.Lock()
	defer server.MapLock.Unlock()
	for _, u := range server.OnlineMap {
		u.C <- msg
	}
}

func (server *Server) handler(conn net.Conn) {
	// handler
	// fmt.Println("connect success")
	defer conn.Close()

	// create user
	user := NewUser(conn, server)
	user.Online()
	
	isLive := make(chan bool)

	// read msg
	go func ()  {
		buf := make([]byte, 4096)
		for {
		    n, err := conn.Read(buf)
			if n == 0 {
				user.Offline()
				return
			}
			if err != nil && err != io.EOF {
				fmt.Println("conn.Read error:", err)
				return
			}

			msg := string(buf[:n - 1])
			user.DoMessage(msg)

			isLive <- true
		}
	}()
	

	for {
		select {
		case <- isLive:

		case <- time.After(time.Second * 30):
			user.SendMsg("you are offline")
			close(user.C)
			conn.Close()
			return
		}
	}
}

// start the server
func (server *Server) Start() {
	// listen
	listener, err := net.Listen("tcp", fmt.Sprintf("%s:%d", server.Ip, server.Port))
	if err != nil {
		fmt.Println("net.Listen error:", err)
		return
	}

	// close
	defer listener.Close();

	// accept
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("listener.Accept error:", err)
			continue
		}

		// handle connections
		go server.handler(conn)
	}
}

func main() {
	server := NewServer("127.0.0.1", 8080)
	server.Start()
}
