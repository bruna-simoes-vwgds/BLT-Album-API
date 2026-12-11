package main

import (
	"album-app/internal/api/server"

	"github.com/gin-gonic/gin"
)

func main() {
	router := server.Run(gin.Default())
	server.Serve(router)
}
