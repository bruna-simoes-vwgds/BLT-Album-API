//go:build integration

package song_test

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
	getAllResponseJsonSchema = "schemas/success_get_all_response_schema.json"
)

func Test_Integration_GET_Songs_Endpoint(t *testing.T) {
	tests := []struct {
		name           string
		url            string
		expectedSchema string
		expectedStatus int
	}{
		{
			name:           "get existing songs returns 200 ok code",
			url:            "/v1/songs",
			expectedSchema: getAllResponseJsonSchema,
			expectedStatus: http.StatusOK,
		},
	}

	for _, args := range tests {
		t.Run(args.name, func(t *testing.T) {

			resp := fixture.DoAPIHTTPRequest(t, http.MethodGet, args.url, bytes.NewBufferString(""))
			defer resp.Body.Close()

			assert.Equal(t, args.expectedStatus, resp.StatusCode)

			jsonMsg, err := io.ReadAll(resp.Body)
			require.NoError(t, err)

			var elements []models.Song
			require.NoError(t, json.Unmarshal(jsonMsg, &elements))

			assert.NotEmpty(t, elements)

			fixture.ValidateJSONSchema(t, args.expectedSchema, jsonMsg)
		})
	}
}

func Test_Integration_GET_All_Songs_Endpoint_With_Fakes(t *testing.T) {
	fakeSongRepository := &repositoriesfakes.FakeSongRepoInterface{}
	fakeAlbumRepository := &repositoriesfakes.FakeAlbumRepoInterface{}

	fakeSongRepository.GetAllSongsReturns(nil, errors.New("database error"))

	resp := fixture.DoAPIHTTPRequestWithFakes(t, http.MethodGet, "/v1/songs", bytes.NewBufferString(""), fakeSongRepository, fakeAlbumRepository)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	jsonMsg, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	fixture.ValidateJSONSchema(t, errorResponseJsonSchema, jsonMsg)

	var response models.DefaultResponse
	assert.NoError(t, json.Unmarshal(jsonMsg, &response))

	// assert that the error message is as expected
	assert.Equal(t, "Error getting all songs: database error", response.Message)
}
