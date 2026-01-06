package todoist

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClient_CompletedAll_Success(t *testing.T) {
	fixture := loadFixture(t, "completed_response.json")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/tasks/completed/by_completion_date", r.URL.Path)
		assert.Equal(t, "Bearer test_token", r.Header.Get("Authorization"))
		assert.NotEmpty(t, r.URL.Query().Get("since"))
		assert.NotEmpty(t, r.URL.Query().Get("until"))

		w.WriteHeader(http.StatusOK)
		w.Write(fixture)
	}))
	defer server.Close()

	client := NewClient(&Config{AccessToken: "test_token"}, WithBaseURL(server.URL))

	var completed Completed
	err := client.CompletedAll(context.Background(), "2024-01-01T00:00:00Z", "2024-01-31T23:59:59Z", &completed)

	assert.NoError(t, err)
	assert.Len(t, completed.Items, 3)
	assert.Equal(t, "completed1", completed.Items[0].ID)
	assert.Equal(t, "Completed task 1", completed.Items[0].Content)
}

func TestClient_CompletedAll_EmptyResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"items": [], "projects": {}}`))
	}))
	defer server.Close()

	client := NewClient(&Config{AccessToken: "test_token"}, WithBaseURL(server.URL))

	var completed Completed
	err := client.CompletedAll(context.Background(), "2024-01-01T00:00:00Z", "2024-01-31T23:59:59Z", &completed)

	assert.NoError(t, err)
	assert.Len(t, completed.Items, 0)
}

func TestClient_CompletedAll_ErrorResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error": "Unauthorized"}`))
	}))
	defer server.Close()

	client := NewClient(&Config{AccessToken: "bad_token"}, WithBaseURL(server.URL))

	var completed Completed
	err := client.CompletedAll(context.Background(), "2024-01-01T00:00:00Z", "2024-01-31T23:59:59Z", &completed)

	assert.Error(t, err)
}

func TestCompleted_UnmarshalJSON(t *testing.T) {
	fixture := loadFixture(t, "completed_response.json")

	var completed Completed
	err := json.Unmarshal(fixture, &completed)

	assert.NoError(t, err)
	assert.Len(t, completed.Items, 3)

	// Verify first completed item
	item := completed.Items[0]
	assert.Equal(t, "completed1", item.ID)
	assert.Equal(t, "task123", item.TaskID)
	assert.Equal(t, "Completed task 1", item.Content)
	assert.Equal(t, "proj1", item.ProjectID)
	assert.Equal(t, "2024-01-10T15:30:00Z", item.CompletedData)
}
