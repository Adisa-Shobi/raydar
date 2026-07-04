package mlworker_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/extractor/mlworker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient_Name(t *testing.T) {
	client, err := mlworker.New(mlworker.Config{BaseURL: "http://localhost", Token: "token"})
	require.NoError(t, err)
	assert.Equal(t, "mlworker", client.Name())
}

func TestClient_ExtractEntities_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/extract_entities", r.URL.Path)
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"entities": []map[string]interface{}{
				{"text": "John", "label": "NAME", "start": 0, "end": 4, "score": 0.99},
			},
		})
	}))
	defer srv.Close()

	client, clientErr := mlworker.New(mlworker.Config{BaseURL: srv.URL, Token: "token"})
	require.NoError(t, clientErr)
	entities, err := client.ExtractEntities(context.Background(), "John Smith", map[string]string{"NAME": "A name"})

	require.Nil(t, err)
	require.Len(t, entities, 1)
	assert.Equal(t, "John", entities[0].Text)
	assert.Equal(t, 0, entities[0].Start)
	assert.Equal(t, 4, entities[0].End)
}

func TestClient_ExtractStructured_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/extract_structured", r.URL.Path)
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(domain.StructuredExtraction{
			Fields: map[string]any{
				"merchant": "Uber",
				"amount":   "15.00",
			},
		})
	}))
	defer srv.Close()

	client, clientErr := mlworker.New(mlworker.Config{BaseURL: srv.URL, Token: "token"})
	require.NoError(t, clientErr)
	data, err := client.ExtractStructured(context.Background(), "Uber ride 15.00", map[string]interface{}{
		"merchant": "string",
		"amount":   "string",
	}, nil)

	require.Nil(t, err)
	require.NotNil(t, data)
	assert.Equal(t, "Uber", data.Fields["merchant"])
	assert.Equal(t, "15.00", data.Fields["amount"])
}
