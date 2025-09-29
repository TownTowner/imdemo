package main

import (
	"fmt"
	"net"
	"strings"
)

type User struct {
	Name   string
	Addr   string
	Chan   chan string
	Conn   net.Conn
	Server *Server
}

func NewUser(conn net.Conn, server *Server) *User {
	addr := conn.RemoteAddr().String()
	u := &User{
		Name:   addr,
		Addr:   addr,
		Chan:   make(chan string),
		Conn:   conn,
		Server: server,
	}
	go u.Listen()
	return u
}

func (u *User) Listen() {
	for {
		msg := <-u.Chan
		u.Conn.Write([]byte(msg + "\n"))
	}
}

func (u *User) Connect() {
	u.Server.mapLock.Lock()
	u.Server.Users[u.Name] = u
	u.Server.mapLock.Unlock()

	// 新用户加入，加入到MsgChan中
	u.Server.MsgChan <- fmt.Sprintf("%s joined", u.Name)
}

func (u *User) Disconnect() {
	u.Server.mapLock.Lock()
	delete(u.Server.Users, u.Name)
	// 用户离开，加入到MsgChan中
	u.Server.MsgChan <- fmt.Sprintf("%s[%s] left", u.Name, u.Addr)

	defer u.Server.mapLock.Unlock()
}

func (u *User) Handle(msg string) {
	if msg == "" {
		// 忽略空消息
		return
	} else if msg == "exit" {
		// 处理退出命令
		u.Disconnect()
		return
	} else if len(msg) >= 7 && msg[:7] == "rename " {
		// 处理重命名命令，格式: rename 新名字
		alExistes := rename(msg, u)
		if alExistes {
			return
		}
	} else if msg == "list" {
		// 处理列出在线用户命令
		listOptions(u)
	} else if msg == "help" {
		// 处理帮助命令
		help(u)
	} else if len(msg) >= 3 && msg[:3] == "to " {
		// 处理私聊命令，格式: to 目标用户 消息
		toMsg(u, msg)
	} else {
		// 默认情况：广播消息给所有人
		u.Server.MsgChan <- fmt.Sprintf("%s: %s", u.Name, msg)
	}
}

func rename(msg string, u *User) bool {
	newName := msg[7:]
	_, check := u.Server.Users[newName]
	if check {
		u.SendMsg("昵称已存在")
		return true
	} else if newName == "" {
		u.SendMsg("昵称不能为空")
	} else {
		u.Server.mapLock.Lock()
		oldName := u.Name
		u.Name = newName
		delete(u.Server.Users, oldName)
		u.Server.Users[newName] = u
		u.Server.mapLock.Unlock()
		u.SendMsg(fmt.Sprintf("您已将昵称改为: %s", newName))
		u.Server.MsgChan <- fmt.Sprintf("%s 改名为 %s", oldName, newName)
	}
	return false
}

func listOptions(u *User) {
	u.SendMsg("在线用户列表:")
	u.Server.mapLock.RLock()
	for _, user := range u.Server.Users {
		status := "(自己)"
		if user.Addr != u.Addr {
			status = ""
		}
		u.SendMsg(fmt.Sprintf("- %s %s", user.Name, status))
	}
	u.Server.mapLock.RUnlock()
}

func help(u *User) {
	u.SendMsg("可用命令:")
	u.SendMsg("- [help]: 显示帮助信息")
	u.SendMsg("- [exit]: 退出聊天室")
	u.SendMsg("- [rename 新名字]: 修改昵称")
	u.SendMsg("- [list]: 列出所有在线用户")
	u.SendMsg("- [to 目标用户 消息]: 发送私聊消息给目标用户")
	u.SendMsg("- 其他任何内容: 发送消息给所有人")
}

func toMsg(u *User, msg string) {
	// 解析私聊命令，格式: to 目标用户 消息
	parts := strings.SplitN(msg[3:], " ", 2)
	if len(parts) != 2 {
		u.SendMsg("私聊命令格式错误")
		return
	}
	targetName := parts[0]
	privateMsg := parts[1]

	// 查找目标用户
	targetUser, check := u.Server.Users[targetName]
	if !check {
		u.SendMsg("目标用户不存在")
		fmt.Printf("no targetUser: %s\n", targetName)
		return
	}

	// 发送私聊消息给目标用户
	targetUser.SendMsg(fmt.Sprintf("[私聊] %s: %s", u.Name, privateMsg))
}

func (u *User) GetMsg() <-chan string {
	return u.Chan
}

func (u *User) SendMsg(msg string) {
	u.Chan <- msg
	// u.Conn.Write([]byte(msg + "\n"))
}
