// 极简 WebSocket 聊天室（单文件版）
//
// 运行:  go run .            （默认监听 127.0.0.1:8090，可用 -addr 覆盖）
// 前端:  ../front/index.html  用浏览器打开，多开几个标签页即可互聊
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// ---------------------------------------------------------------------------
// 消息结构：前后端共用一种 JSON 格式
// ---------------------------------------------------------------------------

type Data struct {
	Ip       string   `json:"ip"`
	User     string   `json:"user"`
	From     string   `json:"from"`
	Type     string   `json:"type"` // handshake / login / user / logout
	Content  string   `json:"content"`
	UserList []string `json:"user_list"`
}

// ---------------------------------------------------------------------------
// 在线用户列表（多 goroutine 读写，用读写锁保护）
// ---------------------------------------------------------------------------

var (
	userMu   sync.RWMutex
	userList []string
)

func addUser(user string) {
	userMu.Lock()
	defer userMu.Unlock()
	for _, u := range userList {
		if u == user {
			return // 同名用户只记一次
		}
	}
	userList = append(userList, user)
}

func removeUser(user string) bool {
	userMu.Lock()
	defer userMu.Unlock()
	for i, u := range userList {
		if u == user {
			userList = append(userList[:i], userList[i+1:]...)
			return true
		}
	}
	return false
}

func listUsers() []string {
	userMu.RLock()
	defer userMu.RUnlock()
	users := make([]string, len(userList))
	copy(users, userList)
	return users
}

// ---------------------------------------------------------------------------
// hub：聊天室核心，一个 goroutine 串行处理注册/注销/广播
// ---------------------------------------------------------------------------

type connection struct {
	ws   *websocket.Conn
	send chan []byte // 发送缓冲：hub 投递广播消息，writer 取出写回客户端
	user string      // 登录后的用户名，空表示未登录
}

type hub struct {
	conns      map[*connection]bool
	broadcast  chan []byte
	register   chan *connection
	unregister chan *connection
}

var h = &hub{
	conns:      make(map[*connection]bool),
	broadcast:  make(chan []byte),
	register:   make(chan *connection),
	unregister: make(chan *connection),
}

func (h *hub) run() {
	for {
		select {
		case c := <-h.register:
			h.conns[c] = true

		case c := <-h.unregister:
			if _, ok := h.conns[c]; ok { // 幂等
				delete(h.conns, c)
				close(c.send) // writer 随之退出并关闭 websocket
			}

		case data := <-h.broadcast:
			for c := range h.conns {
				select {
				case c.send <- data:
				default:
					// 收得太慢、缓冲塞满的客户端直接踢下线，避免拖垮广播
					log.Println("send buffer full, drop slow client")
					delete(h.conns, c)
					close(c.send)
				}
			}
		}
	}
}

// ---------------------------------------------------------------------------
// 连接处理
// ---------------------------------------------------------------------------

var wu = &websocket.Upgrader{
	HandshakeTimeout: 10*time.Second,
	ReadBufferSize:  512,
	WriteBufferSize: 512,
	CheckOrigin:     func(r *http.Request) bool { return true }, // 演示：允许跨域

}

func myws(w http.ResponseWriter, r *http.Request) {
	ws, err := wu.Upgrade(w, r, nil)
	if err != nil {
		log.Println("upgrade failed:", err)
		return
	}
	c := &connection{ws: ws, send: make(chan []byte, 256)}

	h.register <- c
	go c.writer()

	// 前端收到 type=handshake 后才会发送 login
	if b, err := json.Marshal(Data{Type: "handshake"}); err == nil {
		c.send <- b
	}

	c.reader() // 阻塞读取，直到断开或登出

	// ---- 清理：连接已结束 ----
	h.unregister <- c
	if c.user != "" && removeUser(c.user) {
		if b, err := json.Marshal(Data{
			Type: "logout", User: c.user, Content: c.user, UserList: listUsers(),
		}); err == nil {
			h.broadcast <- b
		}
	}
}

func (c *connection) writer() {
	for message := range c.send {
		if err := c.ws.WriteMessage(websocket.TextMessage, message); err != nil {
			log.Println("write failed:", err)
			break
		}
	}
	c.ws.Close()
}

func (c *connection) reader() {
	for {
		_, message, err := c.ws.ReadMessage()
		if err != nil {
			return // 连接已断开
		}
		var msg Data
		if err := json.Unmarshal(message, &msg); err != nil {
			log.Println("invalid message:", string(message), err)
			continue
		}

		switch msg.Type {
		case "login":
			if msg.Content == "" {
				log.Println("login without username")
				continue
			}
			c.user = msg.Content
			addUser(c.user)
			msg.User, msg.From = c.user, c.user
			msg.UserList = listUsers()
			if b, err := json.Marshal(msg); err == nil {
				h.broadcast <- b
			}

		case "user": // 聊天消息
			msg.From = c.user // 前端不传 from，服务端补上发送者
			if b, err := json.Marshal(msg); err == nil {
				h.broadcast <- b
			}

		case "logout":
			return // 结束读取，统一走 myws 的清理逻辑

		default:
			log.Println("unknown message type:", msg.Type)
		}
	}
}

// ---------------------------------------------------------------------------
// 入口
// ---------------------------------------------------------------------------

func main() {
	// 默认不用 8080：本机 8080 已被 ApplicationWebServer.exe 占用
	addr := flag.String("addr", "127.0.0.1:8090", "http listen address")
	flag.Parse()

	go h.run()
	http.HandleFunc("/ws", myws)

	log.Println("websocket server listening on http://" + *addr)
	if err := http.ListenAndServe(*addr, nil); err != nil {
		fmt.Println("err:", err)
	}
}
