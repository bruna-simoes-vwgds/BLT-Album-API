//go:build integration

package fixture

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/xeipuuv/gojsonschema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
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

// SnapshotCollection performs a scan of the provided collection and returns all documents present at the time of the call
func SnapshotCollection(ctx context.Context, collection *mongo.Collection) ([]bson.M, error) {
	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var docs []bson.M
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, err
	}
	return docs, nil
}

// RestoreCollection replaces all documents in a given collection with the provided ones
func RestoreCollection(ctx context.Context, collection *mongo.Collection, docs []bson.M) error {
	if _, err := collection.DeleteMany(ctx, bson.M{}); err != nil {
		return err
	}

	if len(docs) > 0 {
		var original []interface{}
		for _, doc := range docs {
			original = append(original, doc)
		}

		_, err := collection.InsertMany(ctx, original)
		if err != nil {
			return err
		}
	}

	return nil
}
