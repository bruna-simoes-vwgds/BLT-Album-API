//go:build integration

package album_test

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

func Test_Integration_DELETE_Album_Endpoint(t *testing.T) {
	tests := []struct {
		name           string
		url            string
		expectedSchema string
		expectedStatus int
		assertions     func(t *testing.T, respData []byte)
	}{
		{
			name:           "happy path",
			url:            "/v1/album/id/mettalica",
			expectedSchema: successResponseJsonSchema,
			expectedStatus: http.StatusOK,
			assertions: func(t *testing.T, respData []byte) {
				var data models.DefaultResponse
				require.NoError(t, json.Unmarshal(respData, &data))
				assert.Equal(t, "Album was deleted successfully", data.Message)
				assert.Empty(t, data.Warning)
			},
		},
		{
			name:           "error deleting non-existing album",
			url:            "/v1/album/id/XX",
			expectedSchema: errorResponseJsonSchema,
			expectedStatus: http.StatusNotFound,
			assertions: func(t *testing.T, respData []byte) {

				var response models.DefaultResponse
				assert.NoError(t, json.Unmarshal(respData, &response))

				// assert that the error message is as expected
				assert.Equal(t, response.Message, "No album found with id XX")
			},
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

			if args.assertions != nil {
				args.assertions(t, jsonMsg)
			}
		})
	}
}

func Test_Integration_DELETE_Album_Endpoint_With_Fakes(t *testing.T) {
	fakeSongRepository := &repositoriesfakes.FakeSongRepoInterface{}
	fakeAlbumRepository := &repositoriesfakes.FakeAlbumRepoInterface{}

	// set fakes
	fakeAlbumRepository.DeleteAlbumByIdReturns(false, errors.New("database error"))

	resp := fixture.DoAPIHTTPRequestWithFakes(t, http.MethodDelete, "/v1/album/id/mettalica", bytes.NewBufferString(""), fakeSongRepository, fakeAlbumRepository)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	jsonMsg, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	fixture.ValidateJSONSchema(t, errorResponseJsonSchema, jsonMsg)

	var response models.DefaultResponse
	assert.NoError(t, json.Unmarshal(jsonMsg, &response))

	// assert that the error message is as expected
	assert.Equal(t, "Couldn't delete album: database error", response.Message)

}
