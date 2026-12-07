//go:build integration

package song

import (
	"album-app/internal/api/models"
	"album-app/internal/api/repositories/repositoriesfakes"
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
	getResponseJsonSchema   = "schemas/success_get_response_schema.json"
	errorResponseJsonSchema = "schemas/error_message_schema.json"
)

func Test_Integration_GET_Song_Endpoint(t *testing.T) {
	tests := []struct {
		name           string
		url            string
		expectedSchema string
		expectedStatus int
		assertions     func(t *testing.T, respData any)
	}{
		{
			name:           "get existing song returns 200 ok code",
			url:            "/v1/song/id/thriller",
			expectedSchema: getResponseJsonSchema,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "get non-existing song returns 404 code",
			url:            "/v1/song/id/XX",
			expectedSchema: errorResponseJsonSchema,
			expectedStatus: http.StatusNotFound,
			assertions: func(t *testing.T, respData any) {
				data, ok := respData.([]byte)
				require.True(t, ok)

				var response models.DefaultResponse
				assert.NoError(t, json.Unmarshal(data, &response))

				// assert that the error message is as expected
				assert.Equal(t, response.Message, "Song not found")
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

func Test_Integration_GET_Song_Endpoint_With_Fakes(t *testing.T) {
	fakeSongRepository := &repositoriesfakes.FakeSongRepoInterface{}
	fakeAlbumRepository := &repositoriesfakes.FakeAlbumRepoInterface{}

	fakeSongRepository.FindSongByIdReturns(nil, errors.New("database error"))

	resp := fixture.DoAPIHTTPRequestWithFakes(t, http.MethodGet, "/v1/song/id/thriller", bytes.NewBufferString(""), fakeSongRepository, fakeAlbumRepository)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	jsonMsg, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	fixture.ValidateJSONSchema(t, errorResponseJsonSchema, jsonMsg)

	var response models.DefaultResponse
	assert.NoError(t, json.Unmarshal(jsonMsg, &response))

	// assert that the error message is as expected
	assert.Equal(t, "Error getting song: database error", response.Message)
}
