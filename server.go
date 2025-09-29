package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"time"
)

type Server struct {
	Ip   string
	Port int
	// 存储所有用户
	Users map[string]*User
	// 保护Users的读写锁
	mapLock sync.RWMutex
	// 存储所有用户的消息通道
	MsgChan chan string
}

func NewServer(ip string, port int) *Server {
	return &Server{
		Ip:      ip,
		Port:    port,
		Users:   make(map[string]*User),
		MsgChan: make(chan string),
	}
}

func (s *Server) Start() {
	listener, err := net.Listen("tcp", fmt.Sprintf("%s:%d", s.Ip, s.Port))
	if err != nil {
		fmt.Printf("Failed to listen on %s:%d: %v\n", s.Ip, s.Port, err)
		return
	}

	// 启动监听消息通道
	go s.Listen()

	fmt.Printf("Server started on %s:%d\n", s.Ip, s.Port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Printf("Failed to accept connection: %v\n", err)
			continue
		}
		go s.Handle(conn)
	}

	defer listener.Close()
}

func (s *Server) Handle(conn net.Conn) {
	fmt.Printf("New connection: %v\n", conn.LocalAddr())

	// 新用户加入，加入到Users中
	u := NewUser(conn, s)
	u.Connect()
	u.SendMsg("欢迎来到聊天室!")

	isLive := make(chan bool)

	// 接收用户消息
	go func() {
		reader := bufio.NewReader(conn)
		for {
			// 按行读取，直到用户按下回车键
			msg, err := reader.ReadString('\n')
			if err != nil {
				if err == io.EOF {
					fmt.Printf("Connection closed by %s\n", u.Addr)
					u.Disconnect()
				} else {
					fmt.Printf("Failed to read from %s: %v\n", u.Addr, err)
				}
				break
			}

			// 移除消息中的换行符和回车符，确保格式正确
			msg = strings.TrimSpace(msg)

			u.Handle(msg)
			isLive <- true
		}
	}()

	for {
		select {
		case <-isLive:
			continue
		case <-time.After(10 * time.Minute):
			u.SendMsg("您已10分钟未活动，已被自动断开连接")
			u.Disconnect()

			close(isLive)
			close(u.Chan)
			conn.Close()
			return
		}
	}

	defer conn.Close()
}

func (s *Server) Broadcast(msg string) {
	s.mapLock.RLock()
	for _, u := range s.Users {
		u.SendMsg(msg)
	}
	defer s.mapLock.RUnlock()
}

func (s *Server) Listen() {
	for {
		msg := <-s.MsgChan
		fmt.Printf("Broadcast: %s\n", msg)
		s.Broadcast(msg)
	}
}

func (s *Server) Leave(u *User) {
	s.mapLock.Lock()
	defer s.mapLock.Unlock()
	delete(s.Users, u.Addr)
}
