package main

import (
	"encoding/json"
	"flag"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sachaos/todoist/lib"
	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v2"
)

// setupAddTestContext creates a cli.Context for testing the Add command
func setupAddTestContext(t *testing.T, client *todoist.Client, args []string, flags map[string]string) *cli.Context {
	app := &cli.App{
		Name: "todoist",
		Metadata: map[string]interface{}{
			"client": client,
		},
		Commands: []*cli.Command{
			{
				Name: "add",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "parent"},
					&cli.StringFlag{Name: "project-name", Aliases: []string{"N"}},
					&cli.StringFlag{Name: "project-id", Aliases: []string{"P"}},
					&cli.StringFlag{Name: "label-names", Aliases: []string{"L"}},
					&cli.StringFlag{Name: "date", Aliases: []string{"d"}},
					&cli.IntFlag{Name: "priority", Aliases: []string{"p"}},
					&cli.BoolFlag{Name: "reminder", Aliases: []string{"r"}},
				},
			},
		},
	}

	// Build flag set
	set := flag.NewFlagSet("test", flag.ContinueOnError)
	set.String("parent", "", "")
	set.String("project-name", "", "")
	set.String("project-id", "", "")
	set.String("label-names", "", "")
	set.String("date", "", "")
	set.Int("priority", 0, "")
	set.Bool("reminder", false, "")

	// Set flag values
	for name, value := range flags {
		set.Set(name, value)
	}

	// Parse args
	set.Parse(args)

	return cli.NewContext(app, set, nil)
}

func TestAdd_WithValidParent(t *testing.T) {
	addCalled := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()
		assert.NoError(t, err)

		// Check if this is an add command or a sync request
		commandsJSON := r.PostForm.Get("commands")
		if commandsJSON != "" && !addCalled {
			addCalled = true
			var commands []map[string]interface{}
			err = json.Unmarshal([]byte(commandsJSON), &commands)
			assert.NoError(t, err)
			assert.Len(t, commands, 1)

			args := commands[0]["args"].(map[string]interface{})
			assert.Equal(t, "Child task", args["content"])
			assert.Equal(t, "parent123", args["parent_id"])

			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"sync_status": {"uuid": "ok"}}`))
		} else {
			// Sync request
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"items": [], "projects": [], "labels": [], "sections": [], "sync_token": "test"}`))
		}
	}))
	defer server.Close()

	client := todoist.NewClient(&todoist.Config{AccessToken: "test_token"}, todoist.WithBaseURL(server.URL))
	client.Store = &todoist.Store{
		Items: todoist.Items{
			todoist.Item{BaseItem: todoist.BaseItem{HaveID: todoist.HaveID{ID: "parent123"}, Content: "Parent task"}},
		},
	}
	client.Store.ConstructItemTree()

	c := setupAddTestContext(t, client, []string{"Child task"}, map[string]string{
		"parent": "parent123",
	})

	err := Add(c)
	assert.NoError(t, err)
}

func TestAdd_WithParentPrefix(t *testing.T) {
	addCalled := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()
		assert.NoError(t, err)

		commandsJSON := r.PostForm.Get("commands")
		if commandsJSON != "" && !addCalled {
			addCalled = true
			var commands []map[string]interface{}
			err = json.Unmarshal([]byte(commandsJSON), &commands)
			assert.NoError(t, err)

			args := commands[0]["args"].(map[string]interface{})
			// Prefix "par" should resolve to full ID "parent123"
			assert.Equal(t, "parent123", args["parent_id"])

			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"sync_status": {"uuid": "ok"}}`))
		} else {
			// Sync request
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"items": [], "projects": [], "labels": [], "sections": [], "sync_token": "test"}`))
		}
	}))
	defer server.Close()

	client := todoist.NewClient(&todoist.Config{AccessToken: "test_token"}, todoist.WithBaseURL(server.URL))
	client.Store = &todoist.Store{
		Items: todoist.Items{
			todoist.Item{BaseItem: todoist.BaseItem{HaveID: todoist.HaveID{ID: "parent123"}, Content: "Parent task"}},
			todoist.Item{BaseItem: todoist.BaseItem{HaveID: todoist.HaveID{ID: "other456"}, Content: "Other task"}},
		},
	}
	client.Store.ConstructItemTree()

	c := setupAddTestContext(t, client, []string{"Child task"}, map[string]string{
		"parent": "par", // prefix that uniquely matches parent123
	})

	err := Add(c)
	assert.NoError(t, err)
}

func TestAdd_WithNonExistentParent(t *testing.T) {
	client := todoist.NewClient(&todoist.Config{AccessToken: "test_token"})
	client.Store = &todoist.Store{
		Items: todoist.Items{
			todoist.Item{BaseItem: todoist.BaseItem{HaveID: todoist.HaveID{ID: "item123"}, Content: "Existing task"}},
		},
	}
	client.Store.ConstructItemTree()

	c := setupAddTestContext(t, client, []string{"Child task"}, map[string]string{
		"parent": "nonexistent",
	})

	err := Add(c)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "parent task 'nonexistent' not found")
}

func TestAdd_WithoutParent(t *testing.T) {
	addCalled := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()
		assert.NoError(t, err)

		commandsJSON := r.PostForm.Get("commands")
		if commandsJSON != "" && !addCalled {
			addCalled = true
			var commands []map[string]interface{}
			err = json.Unmarshal([]byte(commandsJSON), &commands)
			assert.NoError(t, err)

			args := commands[0]["args"].(map[string]interface{})
			assert.Equal(t, "Root task", args["content"])
			// parent_id should not be set
			_, hasParent := args["parent_id"]
			assert.False(t, hasParent)

			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"sync_status": {"uuid": "ok"}}`))
		} else {
			// Sync request
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"items": [], "projects": [], "labels": [], "sections": [], "sync_token": "test"}`))
		}
	}))
	defer server.Close()

	client := todoist.NewClient(&todoist.Config{AccessToken: "test_token"}, todoist.WithBaseURL(server.URL))
	client.Store = &todoist.Store{
		Items: todoist.Items{},
	}
	client.Store.ConstructItemTree()

	c := setupAddTestContext(t, client, []string{"Root task"}, map[string]string{})

	err := Add(c)
	assert.NoError(t, err)
}

func TestAdd_NoArgs(t *testing.T) {
	client := todoist.NewClient(&todoist.Config{AccessToken: "test_token"})
	client.Store = &todoist.Store{}

	c := setupAddTestContext(t, client, []string{}, map[string]string{})

	err := Add(c)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "add command requires 1 positional argument")
}
