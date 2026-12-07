//go:build integration

package fixture

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/xeipuuv/gojsonschema"
)

func ValidateJSONSchema(t *testing.T, schemaPath string, body []byte) {
	rawSchema, err := os.ReadFile(schemaPath)
	require.NoError(t, err, "failed to read JSON schema file")

	schema := gojsonschema.NewBytesLoader(rawSchema)
	document := gojsonschema.NewBytesLoader(body)

	result, err := gojsonschema.Validate(schema, document)
	require.NoError(t, err, "schema validation error")

	if !result.Valid() {
		var sb strings.Builder
		for _, err := range result.Errors() {
			sb.WriteString(err.String() + "\n")
		}
		t.Fatalf("schema validation failed:\n%s", sb.String())
	}
}
