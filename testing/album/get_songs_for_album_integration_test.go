//go:build integration

package album_test

import (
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
	getAllSongsForAlbumSuccess = "schemas/success_get_songs_for_album_schema.json"
)

func Test_Integration_GET_Songs_By_Album_Endpoint(t *testing.T) {
	tests := []struct {
		name           string
		url            string
		expectedSchema string
		expectedStatus int
		assertions     func(t *testing.T, respData []byte)
	}{
		{
			name:           "get songs for existing album returns 200 code",
			url:            "/v1/album/id/lux/songs",
			expectedSchema: getAllSongsForAlbumSuccess,
			expectedStatus: http.StatusOK,
			assertions: func(t *testing.T, respData []byte) {
				var elements []models.Song
				require.NoError(t, json.Unmarshal(respData, &elements))

				assert.NotEmpty(t, elements)
			},
		},
		{
			name:           "get songs for non-existing album returns 404 code",
			url:            "/v1/album/id/XX/songs",
			expectedSchema: errorResponseJsonSchema,
			expectedStatus: http.StatusNotFound,
			assertions: func(t *testing.T, respData []byte) {
				var response models.DefaultResponse
				require.NoError(t, json.Unmarshal(respData, &response))

				assert.Equal(t, response.Message, "Album not found")
			},
		},
	}

	for _, args := range tests {
		t.Run(args.name, func(t *testing.T) {

			resp := fixture.DoAPIHTTPRequest(t, http.MethodGet, args.url, bytes.NewBufferString(""))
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

func Test_Integration_GET_Songs_By_Album_EndpointWithFakes(t *testing.T) {
	fakeSongRepository := &repositoriesfakes.FakeSongRepoInterface{}
	fakeAlbumRepository := &repositoriesfakes.FakeAlbumRepoInterface{}

	tests := []struct {
		name           string
		url            string
		expectedSchema string
		expectedStatus int
		setFakes       func()
		assertions     func(t *testing.T, respData []byte)
	}{
		{
			name:           "get songs for existing album returns 200 code",
			url:            "/v1/album/id/lux/songs",
			expectedSchema: errorResponseJsonSchema,
			expectedStatus: http.StatusInternalServerError,
			setFakes: func() {
				fakeAlbumRepository.FindAlbumByIdReturns(nil, errors.New("database error"))
			},
			assertions: func(t *testing.T, respData []byte) {
				var response models.DefaultResponse
				require.NoError(t, json.Unmarshal(respData, &response))

				assert.Equal(t, response.Message, "Error getting album: database error")
			},
		},
		{
			name:           "get songs for non-existing album returns 404 code",
			url:            "/v1/album/id/XX/songs",
			expectedSchema: errorResponseJsonSchema,
			expectedStatus: http.StatusInternalServerError,
			setFakes: func() {
				fakeAlbumRepository.FindAlbumByIdReturns(new(models.Album{
					AlbumID:      "lux",
					AlbumName:    "random name",
					ArtistName:   "random artist",
					DateLaunched: "2002-10-21 15:13:00",
					DateAltered:  "2026-04-23 16:26:24",
					Songs:        []string{"berghain", "despecha"},
				}), nil)
				fakeSongRepository.FindSongByIdReturns(nil, errors.New("database error"))
			},
			assertions: func(t *testing.T, respData []byte) {
				var response models.DefaultResponse
				require.NoError(t, json.Unmarshal(respData, &response))

				assert.Equal(t, response.Message, "Error getting songs: database error")
			},
		},
	}

	for _, args := range tests {
		t.Run(args.name, func(t *testing.T) {
			args.setFakes()

			resp := fixture.DoAPIHTTPRequestWithFakes(t, http.MethodGet, args.url, bytes.NewBufferString(""), fakeSongRepository, fakeAlbumRepository)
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
