package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"os"
)

type Client struct {
	ServerIp string
	ServerPort int
	Name string
	Conn net.Conn
	op int
}

func NewClient(serverIp string, serverPort int) *Client {
	// create client object
	client := &Client{
		ServerIp: serverIp,
		ServerPort: serverPort,
		op: 1,
	}

	// connect to server
	conn, err := net.Dial("tcp", fmt.Sprintf("%s:%d", serverIp, serverPort))
	if err != nil {
		fmt.Println("net.Dial error:", err)
		return nil
	}
	client.Conn = conn
	return client
}

func (client *Client) menu() bool {
	fmt.Println("1. public chat")
	fmt.Println("2. private chat")
	fmt.Println("3. update name")
	fmt.Println("0. exit")

	var key int
	fmt.Scanln(&key)

	if key >= 0 && key <= 3 {
		client.op = key
		return true
	} else {
		fmt.Println("input error")
		return false
	}
}

func (client *Client) DealResponse() {
	io.Copy(os.Stdout, client.Conn)
}

func (client *Client) UpdateName() bool {
	fmt.Println("please input your new name:")
	fmt.Scanln(&client.Name)

	sendMsg := "rename|" + client.Name + "\n"
	_, err := client.Conn.Write([]byte(sendMsg))
	if err != nil {
		fmt.Println("conn.Write error:", err)
		return false
	}

	return true
}

func (client *Client) PublicChat(){
	fmt.Println("please input your message:")
	var msg string
	fmt.Scanln(&msg)

	for msg != "exit" {
		if len(msg) != 0 {
			sendMsg := msg + "\n"
			_, err := client.Conn.Write([]byte(sendMsg))
			if err != nil {
				fmt.Println("conn.Write error:", err)
				break
			}

			msg = ""
			fmt.Println("please input your message:")
			fmt.Scanln(&msg)
		}
	}
}

func (client *Client) SelectUser() {
	sendMsg := "who\n"
	_, err := client.Conn.Write([]byte(sendMsg))
	if err != nil {
		fmt.Println("conn.Write error:", err)
		return
	}
}

func (client *Client) PrivateChat() {
	var name string

	client.SelectUser()
	fmt.Println("please input chat user:")
	fmt.Scanln(&name)

	for name != "exit" {
		fmt.Println("please input your message:")
		var chatMsg string
		fmt.Scanln(&chatMsg)

		for chatMsg != "exit" {
			if len(chatMsg) != 0 {
				sendMsg := "to|" + name + "|" + chatMsg + "\n"
				_, err := client.Conn.Write([]byte(sendMsg))
				if err != nil {
					fmt.Println("conn.Write error:", err)
					break
				}

				chatMsg = ""
				fmt.Println("please input your message:")
				fmt.Scanln(&chatMsg)
			}
		}

		client.SelectUser()
		fmt.Println("please input chat user:")
		fmt.Scanln(&name)

	}
}

func (client *Client) Run() {
	for client.op != 0 {
		for client.menu() != true {
		}

		switch client.op {
		case 1:
			client.PublicChat()
		case 2:
			client.PrivateChat()
		case 3:
			client.UpdateName()
		case 0:
			fmt.Println("exit")
		}
	}
}

var serverIp string
var serverPort int

func init() {
	flag.StringVar(&serverIp, "ip", "127.0.0.1", "server ip")
	flag.IntVar(&serverPort, "port", 8080, "server port")
}

func main() {
	flag.Parse()
	
	client := NewClient(serverIp, serverPort)
	if client == nil {
		fmt.Println("client connect failed")
		return
	}
	fmt.Println("client connect success")

	go client.DealResponse()
	
	client.Run()
}
