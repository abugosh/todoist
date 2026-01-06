package todoist

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewClient(t *testing.T) {
	config := &Config{
		AccessToken: "test_token",
		DebugMode:   false,
	}

	client := NewClient(config)

	assert.NotNil(t, client)
	assert.Equal(t, "test_token", client.config.AccessToken)
}

func TestClient_Sync_Success(t *testing.T) {
	fixture := loadFixture(t, "sync_response.json")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/sync", r.URL.Path)
		assert.Equal(t, "Bearer test_token", r.Header.Get("Authorization"))
		assert.Equal(t, "application/x-www-form-urlencoded", r.Header.Get("Content-Type"))

		// Verify sync params
		err := r.ParseForm()
		assert.NoError(t, err)
		assert.Equal(t, "*", r.PostForm.Get("sync_token"))
		assert.Equal(t, "[\"all\"]", r.PostForm.Get("resource_types"))

		w.WriteHeader(http.StatusOK)
		w.Write(fixture)
	}))
	defer server.Close()

	client := NewClient(&Config{AccessToken: "test_token"}, WithBaseURL(server.URL))

	err := client.Sync(context.Background())

	assert.NoError(t, err)
	assert.NotNil(t, client.Store)
	assert.Len(t, client.Store.Items, 4)
	assert.Len(t, client.Store.Projects, 3)
	assert.Equal(t, "test_sync_token_12345", client.Store.SyncToken)
}

func TestClient_Sync_ConstructsTree(t *testing.T) {
	fixture := loadFixture(t, "sync_deep_hierarchy.json")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(fixture)
	}))
	defer server.Close()

	client := NewClient(&Config{AccessToken: "test_token"}, WithBaseURL(server.URL))

	err := client.Sync(context.Background())

	assert.NoError(t, err)
	assert.NotNil(t, client.Store.ItemMap)
	assert.NotNil(t, client.Store.ProjectMap)
	assert.Len(t, client.Store.ItemMap, 5)
	assert.Len(t, client.Store.ProjectMap, 5)

	// Verify tree was constructed
	item := client.Store.FindItem("item_root1")
	assert.NotNil(t, item)
	assert.NotNil(t, item.ChildItem)
}

func TestClient_Sync_ErrorResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error": "Invalid token"}`))
	}))
	defer server.Close()

	client := NewClient(&Config{AccessToken: "bad_token"}, WithBaseURL(server.URL))

	err := client.Sync(context.Background())

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "bad request")
}

func TestClient_ExecCommands_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/sync", r.URL.Path)

		err := r.ParseForm()
		assert.NoError(t, err)

		// Verify commands are JSON-encoded
		commandsJSON := r.PostForm.Get("commands")
		assert.NotEmpty(t, commandsJSON)

		var commands []map[string]interface{}
		err = json.Unmarshal([]byte(commandsJSON), &commands)
		assert.NoError(t, err)
		assert.Len(t, commands, 1)
		assert.Equal(t, "item_add", commands[0]["type"])

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"sync_token": "new_token", "sync_status": {}, "temp_id_mapping": {}}`))
	}))
	defer server.Close()

	client := NewClient(&Config{AccessToken: "test_token"}, WithBaseURL(server.URL))

	commands := Commands{
		NewCommand("item_add", map[string]interface{}{"content": "Test task"}),
	}

	err := client.ExecCommands(context.Background(), commands)
	assert.NoError(t, err)
}

func TestClient_ExecCommands_BatchMultiple(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()
		assert.NoError(t, err)

		commandsJSON := r.PostForm.Get("commands")
		var commands []map[string]interface{}
		err = json.Unmarshal([]byte(commandsJSON), &commands)
		assert.NoError(t, err)
		assert.Len(t, commands, 3)

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"sync_token": "new_token"}`))
	}))
	defer server.Close()

	client := NewClient(&Config{AccessToken: "test_token"}, WithBaseURL(server.URL))

	commands := Commands{
		NewCommand("item_add", map[string]interface{}{"content": "Task 1"}),
		NewCommand("item_add", map[string]interface{}{"content": "Task 2"}),
		NewCommand("item_complete", map[string]interface{}{"id": "123"}),
	}

	err := client.ExecCommands(context.Background(), commands)
	assert.NoError(t, err)
}

func TestClient_ExecCommands_ErrorResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error": "Invalid command"}`))
	}))
	defer server.Close()

	client := NewClient(&Config{AccessToken: "test_token"}, WithBaseURL(server.URL))

	commands := Commands{
		NewCommand("invalid_command", map[string]interface{}{}),
	}

	err := client.ExecCommands(context.Background(), commands)
	assert.Error(t, err)
}

func TestClient_QuickCommand_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/tasks/quick", r.URL.Path)

		err := r.ParseForm()
		assert.NoError(t, err)
		assert.Equal(t, "Buy milk tomorrow @Shopping", r.PostForm.Get("text"))

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"sync_token": "token"}`))
	}))
	defer server.Close()

	client := NewClient(&Config{AccessToken: "test_token"}, WithBaseURL(server.URL))

	err := client.QuickCommand(context.Background(), "Buy milk tomorrow @Shopping")
	assert.NoError(t, err)
}

func TestClient_CompleteItemIDByPrefix_UniqueMatch(t *testing.T) {
	client := NewClient(&Config{AccessToken: "test_token"})
	client.Store = &Store{
		Items: Items{
			makeItem("abc123", "Task 1", "proj1"),
			makeItem("def456", "Task 2", "proj1"),
			makeItem("ghi789", "Task 3", "proj1"),
		},
	}

	id, err := client.CompleteItemIDByPrefix("abc")
	assert.NoError(t, err)
	assert.Equal(t, "abc123", id)
}

func TestClient_CompleteItemIDByPrefix_AmbiguousMatch(t *testing.T) {
	client := NewClient(&Config{AccessToken: "test_token"})
	client.Store = &Store{
		Items: Items{
			makeItem("abc123", "Task 1", "proj1"),
			makeItem("abc456", "Task 2", "proj1"),
			makeItem("def789", "Task 3", "proj1"),
		},
	}

	// "abc" matches both abc123 and abc456
	id, err := client.CompleteItemIDByPrefix("abc")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "ambiguous")
	assert.Equal(t, "abc", id) // Returns original prefix when ambiguous
}

func TestClient_CompleteItemIDByPrefix_NoMatch(t *testing.T) {
	client := NewClient(&Config{AccessToken: "test_token"})
	client.Store = &Store{
		Items: Items{
			makeItem("abc123", "Task 1", "proj1"),
		},
	}

	id, err := client.CompleteItemIDByPrefix("xyz")
	assert.NoError(t, err)
	assert.Equal(t, "xyz", id) // Returns original prefix when no match
}

func TestClient_CompleteItemIDByPrefix_ExactMatch(t *testing.T) {
	client := NewClient(&Config{AccessToken: "test_token"})
	client.Store = &Store{
		Items: Items{
			makeItem("abc", "Task 1", "proj1"),
			makeItem("abcd", "Task 2", "proj1"),
		},
	}

	// "abc" matches both "abc" and "abcd" (both start with "abc")
	id, err := client.CompleteItemIDByPrefix("abc")
	assert.Error(t, err) // Ambiguous
	assert.Equal(t, "abc", id)
}

func TestClient_CompleteItemIDByPrefix_EmptyStore(t *testing.T) {
	client := NewClient(&Config{AccessToken: "test_token"})
	client.Store = &Store{
		Items: Items{},
	}

	id, err := client.CompleteItemIDByPrefix("abc")
	assert.NoError(t, err)
	assert.Equal(t, "abc", id)
}

func TestClient_AddItem(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()
		assert.NoError(t, err)

		commandsJSON := r.PostForm.Get("commands")
		var commands []map[string]interface{}
		err = json.Unmarshal([]byte(commandsJSON), &commands)
		assert.NoError(t, err)
		assert.Len(t, commands, 1)
		assert.Equal(t, "item_add", commands[0]["type"])

		args := commands[0]["args"].(map[string]interface{})
		assert.Equal(t, "New task", args["content"])
		assert.Equal(t, "proj123", args["project_id"])

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"sync_token": "token"}`))
	}))
	defer server.Close()

	client := NewClient(&Config{AccessToken: "test_token"}, WithBaseURL(server.URL))

	item := Item{
		BaseItem: BaseItem{
			HaveProjectID: HaveProjectID{ProjectID: "proj123"},
			Content:       "New task",
		},
	}

	err := client.AddItem(context.Background(), item)
	assert.NoError(t, err)
}

func TestClient_AddItem_WithParent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()
		assert.NoError(t, err)

		commandsJSON := r.PostForm.Get("commands")
		var commands []map[string]interface{}
		err = json.Unmarshal([]byte(commandsJSON), &commands)
		assert.NoError(t, err)
		assert.Len(t, commands, 1)
		assert.Equal(t, "item_add", commands[0]["type"])

		args := commands[0]["args"].(map[string]interface{})
		assert.Equal(t, "Child task", args["content"])
		assert.Equal(t, "parent123", args["parent_id"])

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"sync_token": "token"}`))
	}))
	defer server.Close()

	client := NewClient(&Config{AccessToken: "test_token"}, WithBaseURL(server.URL))

	parentID := "parent123"
	item := Item{
		BaseItem:     BaseItem{Content: "Child task"},
		HaveParentID: HaveParentID{ParentID: &parentID},
	}

	err := client.AddItem(context.Background(), item)
	assert.NoError(t, err)
}

func TestClient_CloseItem_Single(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()
		assert.NoError(t, err)

		commandsJSON := r.PostForm.Get("commands")
		var commands []map[string]interface{}
		err = json.Unmarshal([]byte(commandsJSON), &commands)
		assert.NoError(t, err)
		assert.Len(t, commands, 1)
		assert.Equal(t, "item_close", commands[0]["type"])

		args := commands[0]["args"].(map[string]interface{})
		assert.Equal(t, "item123", args["id"])

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"sync_token": "token"}`))
	}))
	defer server.Close()

	client := NewClient(&Config{AccessToken: "test_token"}, WithBaseURL(server.URL))

	err := client.CloseItem(context.Background(), []string{"item123"})
	assert.NoError(t, err)
}

func TestClient_CloseItem_Multiple(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()
		assert.NoError(t, err)

		commandsJSON := r.PostForm.Get("commands")
		var commands []map[string]interface{}
		err = json.Unmarshal([]byte(commandsJSON), &commands)
		assert.NoError(t, err)
		assert.Len(t, commands, 3)

		for _, cmd := range commands {
			assert.Equal(t, "item_close", cmd["type"])
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"sync_token": "token"}`))
	}))
	defer server.Close()

	client := NewClient(&Config{AccessToken: "test_token"}, WithBaseURL(server.URL))

	err := client.CloseItem(context.Background(), []string{"item1", "item2", "item3"})
	assert.NoError(t, err)
}

func TestClient_DeleteItem(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()
		assert.NoError(t, err)

		commandsJSON := r.PostForm.Get("commands")
		var commands []map[string]interface{}
		err = json.Unmarshal([]byte(commandsJSON), &commands)
		assert.NoError(t, err)
		assert.Len(t, commands, 1)
		assert.Equal(t, "item_delete", commands[0]["type"])

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"sync_token": "token"}`))
	}))
	defer server.Close()

	client := NewClient(&Config{AccessToken: "test_token"}, WithBaseURL(server.URL))

	err := client.DeleteItem(context.Background(), []string{"item123"})
	assert.NoError(t, err)
}

func TestClient_MoveItem(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()
		assert.NoError(t, err)

		commandsJSON := r.PostForm.Get("commands")
		var commands []map[string]interface{}
		err = json.Unmarshal([]byte(commandsJSON), &commands)
		assert.NoError(t, err)
		assert.Len(t, commands, 1)
		assert.Equal(t, "item_move", commands[0]["type"])

		args := commands[0]["args"].(map[string]interface{})
		assert.Equal(t, "item123", args["id"])
		assert.Equal(t, "proj456", args["project_id"])

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"sync_token": "token"}`))
	}))
	defer server.Close()

	client := NewClient(&Config{AccessToken: "test_token"}, WithBaseURL(server.URL))

	item := &Item{
		BaseItem: BaseItem{
			HaveID: HaveID{ID: "item123"},
		},
	}

	err := client.MoveItem(context.Background(), item, "proj456")
	assert.NoError(t, err)
}

func TestClient_AddProject(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()
		assert.NoError(t, err)

		commandsJSON := r.PostForm.Get("commands")
		var commands []map[string]interface{}
		err = json.Unmarshal([]byte(commandsJSON), &commands)
		assert.NoError(t, err)
		assert.Len(t, commands, 1)
		assert.Equal(t, "project_add", commands[0]["type"])

		args := commands[0]["args"].(map[string]interface{})
		assert.Equal(t, "New Project", args["name"])
		assert.Equal(t, "blue", args["color"])

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"sync_token": "token"}`))
	}))
	defer server.Close()

	client := NewClient(&Config{AccessToken: "test_token"}, WithBaseURL(server.URL))

	project := Project{
		Name:  "New Project",
		Color: "blue",
	}

	err := client.AddProject(context.Background(), project)
	assert.NoError(t, err)
}
