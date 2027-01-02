package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rh-ecosystem-edge/eco-goinfra/pkg/oran/api/internal/cluster"
	"github.com/stretchr/testify/assert"
)

func TestAPIErrorFromResponse(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name             string
		contentType      string
		body             string
		expectedError    string
		expectedAPIError bool
	}{
		{
			name:             "problem details",
			contentType:      "application/problem+json",
			body:             `{"status": 500, "title": "Internal Server Error", "detail": "database is down"}`,
			expectedError:    "received error from api: 500 Internal Server Error: database is down",
			expectedAPIError: true,
		},
		{
			name:          "no problem details",
			contentType:   "text/plain",
			body:          "upstream failed",
			expectedError: "received error from api: 500 Internal Server Error: response has no problem details",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				writer.Header().Set("Content-Type", testCase.contentType)
				writer.WriteHeader(http.StatusInternalServerError)
				_, _ = writer.Write([]byte(testCase.body))
			}))
			defer server.Close()

			client, err := cluster.NewClientWithResponses(server.URL)
			assert.NoError(t, err)

			clusterClient := &ClusterClient{ClientWithResponsesInterface: client}
			_, err = clusterClient.GetAllVersions()

			assert.ErrorContains(t, err, testCase.expectedError)
			assert.Equal(t, testCase.expectedAPIError, AsAPIError(err) != nil)
		})
	}
}
