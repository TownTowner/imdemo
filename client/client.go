package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"time"
)

type Client struct {
	ServerIp   string
	ServerPort int
	Name       string
	conn       net.Conn
	flag       int
}

func NewClient(serverIp string, serverPort int) *Client {
	//创建客户端对象
	client := &Client{
		ServerIp:   serverIp,
		ServerPort: serverPort,
		flag:       999,
	}
	//链接server
	conn, err := net.Dial("tcp", fmt.Sprintf("%s:%d", serverIp, serverPort))
	if err != nil {
		fmt.Println("net.Dial error:", err)
		return nil
	}
	//设置客户端名称
	client.Name = fmt.Sprintf("user_%d", time.Now().UnixNano())
	//设置客户端连接
	client.conn = conn
	//返回对象
	return client
}

func (c *Client) menu() bool {
	var flag int
	fmt.Println("1. 公聊")
	fmt.Println("2. 私聊")
	fmt.Println("3. 更新用户名")
	fmt.Println("0. 退出")
	fmt.Scanln(&flag)

	if flag >= 0 && flag <= 3 {
		c.flag = flag
		return true
	} else {
		fmt.Println("输入错误，请输入0-3之间的数字")
		return false
	}
}

// Run 运行客户端
func (c *Client) Run() {
	fmt.Println("Client:", c.Name, "started")
	for c.flag != 0 {
		if !c.menu() {
			continue
		}

		switch c.flag {
		case 1:
			fmt.Println("公聊模式")
			c.PublicChat()
		case 2:
			fmt.Println("私聊模式")
			c.PrivateChat()
		case 3:
			fmt.Println("更新用户名模式")
			c.UpdateName()
		case 0:
			fmt.Println("退出模式")
		}
	}
}

func (c *Client) UpdateName() bool {
	var name string
	fmt.Println("请输入新用户名:")
	fmt.Scanln(&name)
	if len(name) == 0 {
		fmt.Println("用户名不能为空")
		return false
	}
	// 发送更新用户名请求
	_, err := c.conn.Write([]byte(fmt.Sprintf("rename %s\n", name)))
	if err != nil {
		fmt.Println("更新用户名失败:", err)
		return false
	}
	c.Name = name
	fmt.Println("用户名更新成功")
	return true
}

func (c *Client) SearchUsers() {
	// 发送搜索用户请求
	_, err := c.conn.Write([]byte("list\n"))
	if err != nil {
		fmt.Println("搜索用户失败:", err)
		return
	}
}

func (c *Client) PrivateChat() {
	var targetName string
	var msg string

	//先输出用户列表
	c.SearchUsers()

	fmt.Println("请输入目标用户名(输入 exit 退出):")
	fmt.Scanln(&targetName)
	if len(targetName) == 0 {
		fmt.Println("目标用户名不能为空")
		return
	}

	for targetName != "exit" {
		fmt.Println("请输入消息(输入 exit 退出):")
		fmt.Scanln(&msg)

		for msg != "exit" {
			if len(msg) == 0 {
				fmt.Println("消息不能为空")
				continue
			}

			// 发送私聊消息
			sendMsg := fmt.Sprintf("to %s %s\n", targetName, msg)
			_, err := c.conn.Write([]byte(sendMsg))
			if err != nil {
				fmt.Println("发送私聊消息失败:", err)
			} else {
				fmt.Println("消息发送成功")
			}
			fmt.Println("请输入消息(输入 exit 退出):")
			fmt.Scanln(&msg)
		}
		fmt.Println("请输入目标用户名(输入 exit 退出):")
		fmt.Scanln(&targetName)
		if len(targetName) == 0 {
			fmt.Println("目标用户名不能为空")
			continue
		}
	}
	fmt.Println("私聊模式退出")
}

func (c *Client) PublicChat() {
	fmt.Println("请输入消息(输入 exit 退出):")
	var msg string
	fmt.Scanln(&msg)
	if len(msg) == 0 {
		fmt.Println("消息不能为空")
		return
	}

	for msg != "exit" {
		if len(msg) == 0 {
			fmt.Println("消息不能为空")
			continue
		}
		// 发送公聊消息
		_, err := c.conn.Write([]byte(msg + "\n"))
		if err != nil {
			fmt.Println("发送公聊消息失败:", err)
			return
		}
		fmt.Println("请输入消息(输入 exit 退出):")
		fmt.Scanln(&msg)
	}
	fmt.Println("公聊模式退出")
}

func (c *Client) Handle() {
	// 阻塞conn,直接io输出，
	fmt.Println("Handle started")
	io.Copy(os.Stdout, c.conn)

	// for msg := range c.msgChan {
	// 	c.conn.Write([]byte(msg))
	// }
}

var serverIp string
var serverPort int

func init() {
	flag.StringVar(&serverIp, "ip", "127.0.0.1", "服务器IP地址")
	flag.IntVar(&serverPort, "port", 8888, "服务器端口号")
}

// 示例入口函数，用于单独运行客户端
func main() {
	flag.Parse()

	client := NewClient(serverIp, serverPort)
	if client == nil {
		fmt.Println("NewClient error")
		return
	}

	// 启动客户端消息处理
	go client.Handle()

	fmt.Println("Client:", client.Name, "connected to server")
	// 启动客户端
	client.Run()

	// 保持程序运行，而不是使用空select
	fmt.Println("按Enter键退出客户端...")
	var input string
	fmt.Scanln(&input)

	fmt.Println("客户端正在关闭...")
}
