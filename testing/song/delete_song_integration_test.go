//go:build integration

package song_test

import (
	"album-app/internal/api/database"
	"album-app/internal/api/models"
	repositoriesfakes "album-app/testing/fakes"
	"album-app/testing/fixture"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Integration_DELETE_Song_Endpoint(t *testing.T) {
	tests := []struct {
		name           string
		url            string
		expectedSchema string
		expectedStatus int
	}{
		{
			name:           "delete existing song returns 200 ok code",
			url:            "/v1/song/id/thriller",
			expectedSchema: successResponseJsonSchema,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "delete non-existing song returns 404 not found code",
			url:            "/v1/song/id/XX",
			expectedSchema: errorResponseJsonSchema,
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, args := range tests {
		t.Run(args.name, func(t *testing.T) {

			dbHandler := database.DBHandler{}
			dbHandler.InitializeMongoDB()

			defer dbHandler.DisconnectMongoDB()

			songsCollection := dbHandler.MongoDb.Collection("songs")
			albumsCollection := dbHandler.MongoDb.Collection("albums")

			songsSnapshot, err := fixture.SnapshotCollection(t.Context(), songsCollection)
			require.NoError(t, err)
			albumSnapshot, err := fixture.SnapshotCollection(t.Context(), albumsCollection)
			require.NoError(t, err)

			defer func() {
				err = fixture.RestoreCollection(t.Context(), songsCollection, songsSnapshot)
				require.NoError(t, err)
				err = fixture.RestoreCollection(t.Context(), albumsCollection, albumSnapshot)
				require.NoError(t, err)
			}()

			resp := fixture.DoAPIHTTPRequest(t, http.MethodDelete, args.url, bytes.NewBufferString(""))
			defer resp.Body.Close()

			assert.Equal(t, args.expectedStatus, resp.StatusCode)

			jsonMsg, err := io.ReadAll(resp.Body)
			require.NoError(t, err)

			fixture.ValidateJSONSchema(t, args.expectedSchema, jsonMsg)
		})
	}
}

func Test_Integration_DELETE_Song_Endpoint_With_Fakes(t *testing.T) {
	fakeSongRepository := &repositoriesfakes.FakeSongRepoInterface{}
	fakeAlbumRepository := &repositoriesfakes.FakeAlbumRepoInterface{}

	tests := []struct {
		name          string
		setFakes      func()
		expectedError string
	}{
		{
			name: "error deleting song by id from DB",
			setFakes: func() {
				fakeSongRepository.DeleteSongByIdReturns(false, errors.New("database error"))
			},
		},
		{
			name: "error deleting song from respective album",
			setFakes: func() {
				fakeSongRepository.DeleteSongByIdReturns(true, nil)
				fakeAlbumRepository.DeleteSongByIdInAlbumReturns(0, errors.New("database error"))
			},
		},
	}

	for _, args := range tests {
		t.Run(args.name, func(t *testing.T) {
			args.setFakes()

			resp := fixture.DoAPIHTTPRequestWithFakes(t, http.MethodDelete, "/v1/song/id/thriller", bytes.NewBufferString(""), fakeSongRepository, fakeAlbumRepository)
			defer resp.Body.Close()

			assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

			jsonMsg, err := io.ReadAll(resp.Body)
			require.NoError(t, err)

			fixture.ValidateJSONSchema(t, errorResponseJsonSchema, jsonMsg)

			var response models.DefaultResponse
			assert.NoError(t, json.Unmarshal(jsonMsg, &response))

			// assert that the error message is as expected
			assert.Equal(t, "Couldn't delete song: database error", response.Message)
		})
	}
}
