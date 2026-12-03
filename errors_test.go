package registryclient

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStatusError_A404MatchesErrNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"errors":[{"code":"MANIFEST_UNKNOWN"}]}`))
	}))
	defer server.Close()
	client := &BaseClient{HTTPClient: &http.Client{}, BaseURL: server.URL}

	err := client.DeleteManifest(context.Background(), "myrepo", "sha256:digest")

	require.ErrorIs(t, err, ErrNotFound)
	var statusErr *StatusError
	require.ErrorAs(t, err, &statusErr)
	assert.Equal(t, http.StatusNotFound, statusErr.StatusCode)
	assert.Equal(t, "delete manifest failed: 404 Not Found - {\"errors\":[{\"code\":\"MANIFEST_UNKNOWN\"}]}", err.Error())
}

func TestStatusError_OtherStatusesDoNotMatchErrNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusMethodNotAllowed)
	}))
	defer server.Close()
	client := &BaseClient{HTTPClient: &http.Client{}, BaseURL: server.URL}

	_, err := client.GetManifest(context.Background(), "myrepo", "latest")

	require.Error(t, err)
	assert.NotErrorIs(t, err, ErrNotFound)
	var statusErr *StatusError
	require.ErrorAs(t, err, &statusErr)
	assert.Equal(t, http.StatusMethodNotAllowed, statusErr.StatusCode)
}

func TestGitHubClient_DeletingAnUnknownReferenceMatchesErrNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode([]GitHubPackageVersion{{ID: 1, Name: "sha256:other"}})
	}))
	defer server.Close()
	client := NewGitHubClient("testuser", "test-token")
	client.api = &githubPackagesAPI{baseClient: client.BaseClient, apiToken: "test-token", baseURL: server.URL}

	err := client.DeleteManifest(context.Background(), "user/my-app", "v9.9.9")

	require.ErrorIs(t, err, ErrNotFound)
	assert.Equal(t, "package version not found for reference: v9.9.9", err.Error())
}
