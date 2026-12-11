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

const (
	successResponseJsonSchema = "schemas/success_response_schema.json"
	defaultBody               = `{
		"album_id": "random_album",
		"album_name": "Random album",
		"artist_name": "Random artist",
		"date_launched": "2002-10-21 15:13:00"
	}`
	defaultBodyWithSongs = `{
		"album_id": "random_album",
		"album_name": "Random album",
		"artist_name": "Random artist",
		"date_launched": "2002-10-21 15:13:00",
		"songs": [ "non_existing_song1", "non_existing_song2" ]
	}`
)

func Test_Integration_POST_Album_Endpoint(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		expectedSchema string
		expectedStatus int
		assertions     func(t *testing.T, respData []byte)
	}{
		{
			name:           "happy path",
			body:           defaultBody,
			expectedSchema: successResponseJsonSchema,
			expectedStatus: http.StatusCreated,
			assertions: func(t *testing.T, respData []byte) {
				var data models.DefaultResponse
				require.NoError(t, json.Unmarshal(respData, &data))
				assert.Equal(t, "Album was created successfully", data.Message)
				assert.Empty(t, data.Warning)
			},
		},
		{
			name: "error inserting already existing album",
			body: `{
				"album_id": "mettalica",
				"album_name": "Random album",
				"artist_name": "Random artist",
				"date_launched": "2002-10-21 15:13:00"
			}`,
			expectedSchema: errorResponseJsonSchema,
			expectedStatus: http.StatusConflict,
			assertions: func(t *testing.T, respData []byte) {

				var response models.DefaultResponse
				assert.NoError(t, json.Unmarshal(respData, &response))

				// assert that the error message is as expected
				assert.Equal(t, response.Message, "An album entry already exists with that id")
			},
		},
		{
			name: "error processing malformed body",
			body: `{
				"album_id": "random_album",
				"album_name": "Random album",
				"artist_name": "Random artist",
				"date_launched": "2002-10-21 15:13:00",
			}`,
			expectedSchema: errorResponseJsonSchema,
			expectedStatus: http.StatusBadRequest,
			assertions: func(t *testing.T, respData []byte) {
				var response models.DefaultResponse
				assert.NoError(t, json.Unmarshal(respData, &response))

				// assert that the error message is as expected
				assert.Equal(t, response.Message, "Request body malformed")
			},
		},
		{
			name:           "Some songs were not in the DB",
			body:           defaultBodyWithSongs,
			expectedSchema: successResponseJsonSchema,
			expectedStatus: http.StatusCreated,
			assertions: func(t *testing.T, respData []byte) {
				var data models.DefaultResponse
				require.NoError(t, json.Unmarshal(respData, &data))
				assert.Equal(t, "Album was created successfully", data.Message)
				assert.Equal(t, "Some songs not found in the database were not added to the album: "+
					"non_existing_song1, non_existing_song2", data.Warning)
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

			resp := fixture.DoAPIHTTPRequest(t, http.MethodPost, "/v1/album", bytes.NewBufferString(args.body))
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

func Test_Integration_POST_Album_Endpoint_With_Fakes(t *testing.T) {
	fakeSongRepository := &repositoriesfakes.FakeSongRepoInterface{}
	fakeAlbumRepository := &repositoriesfakes.FakeAlbumRepoInterface{}

	tests := []struct {
		name          string
		setFakes      func()
		expectedError string
	}{
		{
			name: "error getting album by id from DB",
			setFakes: func() {
				fakeAlbumRepository.FindAlbumByIdReturns(nil, errors.New("database error"))
			},
			expectedError: "Error in database search: ",
		},
		{
			name: "error getting song by id from DB",
			setFakes: func() {
				fakeAlbumRepository.FindAlbumByIdReturns(nil, nil)
				fakeSongRepository.FindSongByIdReturns(nil, errors.New("database error"))
			},
			expectedError: "Error occurred while creating the album: ",
		},
	}

	for _, args := range tests {
		t.Run(args.name, func(t *testing.T) {
			args.setFakes()

			resp := fixture.DoAPIHTTPRequestWithFakes(t, http.MethodPost, "/v1/album", bytes.NewBufferString(defaultBodyWithSongs), fakeSongRepository, fakeAlbumRepository)
			defer resp.Body.Close()

			assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

			jsonMsg, err := io.ReadAll(resp.Body)
			require.NoError(t, err)

			fixture.ValidateJSONSchema(t, errorResponseJsonSchema, jsonMsg)

			var response models.DefaultResponse
			assert.NoError(t, json.Unmarshal(jsonMsg, &response))

			// assert that the error message is as expected
			assert.Equal(t, args.expectedError+"database error", response.Message)
		})
	}
}
