package network

import (
	"net/http"
	"websocket_course/types"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var Upgrader = &websocket.Upgrader{
	ReadBufferSize:  types.SocketBufferSize,
	WriteBufferSize: types.MessageBufferSize,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

type message struct {
	Name    string
	Message string
	Time    int64
}

type Room struct {
	Forward chan *message // 수신되는 메세지를 보관하는 값
	// 들어오는 메세지를 다른 클라이언트들에게 전송합니다.
	Join  chan *Client // Socket이 연결되는 경우에 작동
	Leave chan *Client // Socket이 끊어지는 경우에 대해서 작동

	Clients map[*Client]bool // 현재 방에 있는 Client 정보를 저장
}

type Client struct {
	Send   chan *message
	Room   *Room
	Name   string
	Socket *websocket.Conn
}

func NewRoom() *Room {
	return &Room{
		Forward: make(chan *message),
		Join:    make(chan *Client),
		Leave:   make(chan *Client),
		Clients: make(map[*Client]bool),
	}
}

func (r *Room) SocketServe(c *gin.Context) {
	socket, err := Upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		panic(err)
	}

	userCookie, err := c.Request.Cookie("auth")
	if err != nil {
		panic(err)
	}

	client := &Client{
		Socket: socket,
		Send:   make(chan *message, types.MessageBufferSize),
		Room:   r,
		Name:   userCookie.Value,
	}
	r.Join <- client
	// 여기까지 로직이 진행 중

	// defer로 함수 종료 시, 실행
	defer func() { r.Leave <- client }()

}
