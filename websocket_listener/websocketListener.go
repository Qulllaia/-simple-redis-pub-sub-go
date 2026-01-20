package websocket_listener

import (
	goContext "context"
	"fmt"
	"net/http"

	"main/global"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
)

type WSListener struct {
	RDB           *redis.Client
	ContextForSub goContext.Context
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func (wsl *WSListener) StartWSListen(context *gin.Context) {
	conn, err := upgrader.Upgrade(context.Writer, context.Request, nil)
	if err != nil {
		panic(fmt.Errorf("Error case: %s", err.Error()))
	}

	pubsub := wsl.RDB.Subscribe(wsl.ContextForSub, global.CHANNELNAME)
	defer pubsub.Close()

	pubsubChannel := pubsub.Channel()

	for {
		select {
		case messageFromSub := <-pubsubChannel:
			data := []byte(messageFromSub.Payload)
			conn.WriteMessage(1, data)

			fmt.Println(string(data))

		case <-wsl.ContextForSub.Done():
			return
		}
	}
}
