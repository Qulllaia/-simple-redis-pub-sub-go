package controller

import (
	goContext "context"

	"main/global"
	ws "main/websocket_listener"

	"github.com/gin-gonic/gin"

	"github.com/redis/go-redis/v9"
)

type Controller struct {
	WSL ws.WSListener

	RDB           *redis.Client
	ContextForPub goContext.Context
}

func (c *Controller) Pub(context *gin.Context) {
	c.RDB.Publish(c.ContextForPub, global.CHANNELNAME, "message")
}

func (c *Controller) Sub(context *gin.Context) {
	c.WSL.StartWSListen(context)
}
