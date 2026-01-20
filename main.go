package main

import (
	"context"
	"fmt"

	c "main/controller"
	ws "main/websocket_listener"

	r "main/router"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func main() {
	app := gin.Default()
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	ctx := context.Background()
	defer ctx.Done()

	wsl := ws.WSListener{RDB: rdb, ContextForSub: ctx}
	controller := c.Controller{WSL: wsl, RDB: rdb, ContextForPub: ctx}

	r.CreateRouters(app, &controller)

	err := app.Run(":6000")
	if err != nil {
		panic(fmt.Errorf("Error case at start: %s", err.Error()))
	}
}
