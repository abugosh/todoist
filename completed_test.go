package main

import (
	"flag"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sachaos/todoist/lib"
	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v2"
)

// setupCompletedTestContext creates a cli.Context for testing the CompletedList command
func setupCompletedTestContext(t *testing.T, client *todoist.Client, flags map[string]string) *cli.Context {
	app := &cli.App{
		Name: "todoist",
		Metadata: map[string]interface{}{
			"client": client,
		},
		Commands: []*cli.Command{
			{
				Name: "completed-list",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "filter", Aliases: []string{"f"}},
					&cli.StringFlag{Name: "since", Aliases: []string{"s"}},
					&cli.StringFlag{Name: "until", Aliases: []string{"u"}},
				},
			},
		},
	}

	// Build flag set
	set := flag.NewFlagSet("test", flag.ContinueOnError)
	set.String("filter", "", "")
	set.String("since", "", "")
	set.String("until", "", "")
	set.Bool("header", false, "")
	set.Bool("color", false, "")
	set.Bool("csv", false, "")

	// Set flag values
	for name, value := range flags {
		set.Set(name, value)
	}

	// Initialize writer for test (TSV to discard output)
	writer = NewTSVWriter(io.Discard)

	return cli.NewContext(app, set, nil)
}

func TestCompletedList_DefaultDateRange(t *testing.T) {
	var capturedSince, capturedUntil string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedSince = r.URL.Query().Get("since")
		capturedUntil = r.URL.Query().Get("until")

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"items": [], "projects": {}}`))
	}))
	defer server.Close()

	client := todoist.NewClient(&todoist.Config{AccessToken: "test_token"}, todoist.WithBaseURL(server.URL))
	client.Store = &todoist.Store{
		Projects: todoist.Projects{},
	}

	c := setupCompletedTestContext(t, client, map[string]string{})

	err := CompletedList(c)
	assert.NoError(t, err)

	// Verify default 30-day range was used
	sinceTime, err := time.Parse(time.RFC3339, capturedSince)
	assert.NoError(t, err)

	untilTime, err := time.Parse(time.RFC3339, capturedUntil)
	assert.NoError(t, err)

	// Since should be approximately 30 days before until
	diff := untilTime.Sub(sinceTime)
	assert.InDelta(t, 30*24*time.Hour, diff, float64(time.Hour)) // Allow 1 hour tolerance
}

func TestCompletedList_CustomSinceFlag(t *testing.T) {
	var capturedSince, capturedUntil string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedSince = r.URL.Query().Get("since")
		capturedUntil = r.URL.Query().Get("until")

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"items": [], "projects": {}}`))
	}))
	defer server.Close()

	client := todoist.NewClient(&todoist.Config{AccessToken: "test_token"}, todoist.WithBaseURL(server.URL))
	client.Store = &todoist.Store{
		Projects: todoist.Projects{},
	}

	customSince := "2024-01-01T00:00:00Z"
	c := setupCompletedTestContext(t, client, map[string]string{
		"since": customSince,
	})

	err := CompletedList(c)
	assert.NoError(t, err)

	// Since should be the custom value
	assert.Equal(t, customSince, capturedSince)

	// Until should be "now" (default)
	untilTime, err := time.Parse(time.RFC3339, capturedUntil)
	assert.NoError(t, err)
	assert.WithinDuration(t, time.Now().UTC(), untilTime, time.Minute)
}

func TestCompletedList_CustomUntilFlag(t *testing.T) {
	var capturedSince, capturedUntil string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedSince = r.URL.Query().Get("since")
		capturedUntil = r.URL.Query().Get("until")

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"items": [], "projects": {}}`))
	}))
	defer server.Close()

	client := todoist.NewClient(&todoist.Config{AccessToken: "test_token"}, todoist.WithBaseURL(server.URL))
	client.Store = &todoist.Store{
		Projects: todoist.Projects{},
	}

	customUntil := "2024-06-15T23:59:59Z"
	c := setupCompletedTestContext(t, client, map[string]string{
		"until": customUntil,
	})

	err := CompletedList(c)
	assert.NoError(t, err)

	// Until should be the custom value
	assert.Equal(t, customUntil, capturedUntil)

	// Since should still use 30-day offset from "now" (not from the custom until)
	sinceTime, err := time.Parse(time.RFC3339, capturedSince)
	assert.NoError(t, err)
	expectedSince := time.Now().UTC().AddDate(0, 0, -30)
	assert.WithinDuration(t, expectedSince, sinceTime, time.Minute)
}

func TestCompletedList_BothFlags(t *testing.T) {
	var capturedSince, capturedUntil string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedSince = r.URL.Query().Get("since")
		capturedUntil = r.URL.Query().Get("until")

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"items": [], "projects": {}}`))
	}))
	defer server.Close()

	client := todoist.NewClient(&todoist.Config{AccessToken: "test_token"}, todoist.WithBaseURL(server.URL))
	client.Store = &todoist.Store{
		Projects: todoist.Projects{},
	}

	customSince := "2024-01-01T00:00:00Z"
	customUntil := "2024-06-30T23:59:59Z"
	c := setupCompletedTestContext(t, client, map[string]string{
		"since": customSince,
		"until": customUntil,
	})

	err := CompletedList(c)
	assert.NoError(t, err)

	// Both values should be the custom values
	assert.Equal(t, customSince, capturedSince)
	assert.Equal(t, customUntil, capturedUntil)
}
