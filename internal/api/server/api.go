package server

import (
	"album-app/internal/api/handlers"
	"album-app/internal/api/models"
	"album-app/internal/api/routes"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func Serve(router *gin.Engine) {
	err := router.Run(":" + os.Getenv("GO_LISTENING_PORT"))
	if err != nil {
		log.Fatal("Error running gin server: ", err)
		return
	}
}

func Run(router *gin.Engine) *gin.Engine {
	router.Use(SetContentType())
	router.NoRoute(NotFoundError())

	app := buildApp()
	defer app.DatabaseHandler.DisconnectMongoDB()
	loadEndpoints(router, app)

	return router
}

func SetContentType() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Writer.Header().Set("Content-Type", "application/json")
		ctx.Next()
	}
}

func NotFoundError() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.JSON(http.StatusNotFound, models.CreateResponseMessage("Endpoint not found"))
	}
}

func loadEndpoints(router *gin.Engine, app *App) {
	v1 := router.Group("/api/v1")
	{
		routes.LoadAlbumRoutes(v1, *app.AlbumHandler)
		routes.LoadSongRoutes(v1, *app.SongHandler)
		routes.HealthCheck(v1, handlers.GeneralHandler{})
	}
}
