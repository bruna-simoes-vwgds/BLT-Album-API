//go:build integration

package fixture

import (
	"album-app/internal/api/database"
	"album-app/internal/api/handlers"
	"album-app/internal/api/routes"
	"album-app/internal/api/server"
	"album-app/internal/api/services"
	repositoriesfakes "album-app/testing/fakes"
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func DoAPIHTTPRequestHealthcheck(method, url string) *http.Response {
	gin.SetMode(gin.TestMode)
	engine := gin.New()

	writer := httptest.NewRecorder()

	engine = server.Run(engine)

	req := httptest.NewRequest(method, url, bytes.NewBufferString(""))
	engine.ServeHTTP(writer, req)

	return writer.Result()
}

func DoAPIHTTPRequest(
	t *testing.T,
	method, url string, body io.Reader,
) *http.Response {

	require.NoError(t, setupTestEnv(t))

	req := httptest.NewRequest(method, url, body)

	writer := httptest.NewRecorder()

	gin.SetMode(gin.TestMode)
	engine := gin.New()

	dbHandler := database.DBHandler{}
	dbHandler.InitializeMongoDB()

	defer dbHandler.DisconnectMongoDB()

	albumHandler := handlers.NewAlbumHandler(&dbHandler)
	songHandler := handlers.NewSongHandler(&dbHandler)

	v1 := engine.Group("/v1/")
	{
		routes.LoadAlbumRoutes(v1, *albumHandler)
		routes.LoadSongRoutes(v1, *songHandler)
		routes.HealthCheck(v1, handlers.GeneralHandler{})
	}

	engine.ServeHTTP(writer, req)

	return writer.Result()
}

func DoAPIHTTPRequestWithFakes(
	t *testing.T,
	method, url string, body io.Reader,
	fakeSongRepository *repositoriesfakes.FakeSongRepoInterface,
	fakeAlbumRepository *repositoriesfakes.FakeAlbumRepoInterface,
) *http.Response {

	require.NoError(t, setupTestEnv(t))

	req := httptest.NewRequest(method, url, body)

	writer := httptest.NewRecorder()

	gin.SetMode(gin.TestMode)
	engine := gin.New()

	albumService := services.AlbumService{
		AlbumRepository: fakeAlbumRepository,
		SongRepository:  fakeSongRepository,
	}

	songService := services.SongService{
		SongRepository:  fakeSongRepository,
		AlbumRepository: fakeAlbumRepository,
	}

	albumHandler := handlers.AlbumHandler{Service: &albumService}
	songHandler := handlers.SongHandler{Service: &songService}

	v1 := engine.Group("/v1/")
	{
		routes.LoadAlbumRoutes(v1, albumHandler)
		routes.LoadSongRoutes(v1, songHandler)
		routes.HealthCheck(v1, handlers.GeneralHandler{})
	}

	engine.ServeHTTP(writer, req)

	return writer.Result()
}

func setupTestEnv(t testing.TB) error {
	t.Helper()

	t.Setenv("INTEGRATION_CONNECTION_STRING", os.Getenv("INTEGRATION_CONNECTION_STRING"))
	t.Setenv("MONGO_URI", os.Getenv("MONGO_URI"))
	t.Setenv("ALBUM_COLLECTION_NAME", os.Getenv("ALBUM_COLLECTION_NAME"))
	t.Setenv("SONG_COLLECTION_NAME", os.Getenv("SONG_COLLECTION_NAME"))

	return nil
}
