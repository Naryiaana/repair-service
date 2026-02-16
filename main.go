package main

import "github.com/gin-gonic/gin"

func main() {
	r := gin.Default()
	ConnectDatabase()

	r.POST("/requests", CreateRequest)
	r.GET("/requests", GetRequests)
	r.PUT("/requests/:id/status", UpdateStatus)

	r.Run(":8080")
}
