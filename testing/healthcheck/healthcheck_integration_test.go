//go:build integration

package healthcheck

import (
	"album-app/testing/fixture"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Integration_Healthcheck_Endpoint(t *testing.T) {

	t.Run("healthcheck test", func(t *testing.T) {

		resp := fixture.DoAPIHTTPRequestHealthcheck(http.MethodGet, "/api/v1/health")
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		jsonMsg, err := io.ReadAll(resp.Body)
		require.NoError(t, err)

		var defaultMessage struct {
			Message string `json:"message"`
		}
		require.NoError(t, json.Unmarshal(jsonMsg, &defaultMessage))

		assert.Equal(t, defaultMessage.Message, "healthy")

	})
}
