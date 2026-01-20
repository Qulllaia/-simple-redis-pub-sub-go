package router

import (
	c "main/controller"

	"github.com/gin-gonic/gin"
)

func CreateRouters(app *gin.Engine, controller *c.Controller) {
	app.GET("/sub", controller.Sub)

	app.POST("/pub", controller.Pub)
}
