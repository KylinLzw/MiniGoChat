package main

import (
	"net"
	"strings"
)

type User struct {
	Name   string
	Addr   string
	C      chan string
	Conn   net.Conn
	Server *Server
}

func NewUser(conn net.Conn, server *Server) *User {
	clientAddr := conn.RemoteAddr().String()
	user := &User{
		Name: clientAddr,
		Addr: clientAddr,
		C:    make(chan string),
		Conn: conn,
		Server: server,
	}

	go user.ListenMessage()

	return user
}

func (user *User) ListenMessage() {
    for {
		msg := <- user.C

		user.Conn.Write([]byte(msg + "\n"))
	}
}

func (user *User) Online() {
	// add new user to onlineMap
	user.Server.MapLock.Lock()
	user.Server.OnlineMap[user.Name] = user
	user.Server.MapLock.Unlock()

	// Broadcast new user online
	user.Server.Broadcast(user, "Online")
}

func (user *User) Offline() {
	// remove user from onlineMap
	user.Server.MapLock.Lock()
	delete(user.Server.OnlineMap, user.Name)
	user.Server.MapLock.Unlock()

	// Broadcast user offline
	user.Server.Broadcast(user, "Offline")
}

func (user *User) DoMessage(msg string) {
	if msg == "who" {
		// show all online users
		user.Server.MapLock.Lock()
		for _, cli := range user.Server.OnlineMap {
			onlineMsg := cli.Name
			user.SendMsg(onlineMsg)
		}
		user.Server.MapLock.Unlock()
	} else if len(msg) > 7 && msg[:7] == "rename|" {
		// change name
		newName := strings.Split(msg, "|")[1]
		_, ok := user.Server.OnlineMap[newName]
		if ok {
			user.SendMsg("The name has been occupied, please change another one")
		} else {
			user.Server.MapLock.Lock()
			delete(user.Server.OnlineMap, user.Name)
			user.Server.OnlineMap[newName] = user
			user.Server.MapLock.Unlock()

			user.Name = newName
			user.SendMsg("Your name has been changed to " + user.Name)
		}
	} else if len(msg) > 4 && msg[:3] == "to|" {
		// private chat
		remoteName := strings.Split(msg, "|")[1]
		if remoteName == "" {
			user.SendMsg("Please enter the name of the user you want to chat with")
			return
		}
		remoteUser, ok := user.Server.OnlineMap[remoteName]
		if !ok {
			user.SendMsg("The user you want to chat with is not online")
			return
		}

		content := strings.Split(msg, "|")[2]
		if content == "" {
			user.SendMsg("Please enter the content you want to send")
			return
		}
		remoteUser.SendMsg(content)
	
	} else {
    	user.Server.Broadcast(user, msg)
	}
}

func (user *User) SendMsg(msg string) {
    user.Conn.Write([]byte(msg + "\n"))
}