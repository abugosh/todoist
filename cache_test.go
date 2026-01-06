package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	todoist "github.com/sachaos/todoist/lib"
	"github.com/stretchr/testify/assert"
)

func TestReadCache_VersionMismatch(t *testing.T) {
	// Create a temp cache file with an old version
	tmpDir := t.TempDir()
	cacheFile := filepath.Join(tmpDir, "cache.json")

	store := &todoist.Store{
		CacheVersion: "v0", // Old version
		SyncToken:    "test_token",
		Projects:     todoist.Projects{},
	}
	data, err := json.Marshal(store)
	assert.NoError(t, err)
	err = os.WriteFile(cacheFile, data, 0644)
	assert.NoError(t, err)

	// Try to read it
	var loadedStore todoist.Store
	err = ReadCache(cacheFile, &loadedStore)

	assert.Error(t, err)
	assert.True(t, errors.Is(err, ErrCacheVersionMismatch))
	assert.Contains(t, err.Error(), "v0")
	assert.Contains(t, err.Error(), todoist.CacheVersion)
}

func TestReadCache_InvalidJSON(t *testing.T) {
	tmpDir := t.TempDir()
	cacheFile := filepath.Join(tmpDir, "cache.json")

	// Write invalid JSON
	err := os.WriteFile(cacheFile, []byte("not valid json {{{"), 0644)
	assert.NoError(t, err)

	var store todoist.Store
	err = ReadCache(cacheFile, &store)

	assert.Error(t, err)
	assert.True(t, errors.Is(err, ErrCacheParseError))
}

func TestReadCache_FileNotFound(t *testing.T) {
	var store todoist.Store
	err := ReadCache("/nonexistent/path/cache.json", &store)

	assert.Error(t, err)
	assert.True(t, errors.Is(err, ErrCacheReadError))
	assert.Contains(t, err.Error(), "does not exist")
}

func TestReadCache_MissingSyncToken(t *testing.T) {
	tmpDir := t.TempDir()
	cacheFile := filepath.Join(tmpDir, "cache.json")

	// Create cache with current version but no sync token
	store := &todoist.Store{
		CacheVersion: todoist.CacheVersion,
		SyncToken:    "", // Missing
		Projects:     todoist.Projects{},
	}
	data, err := json.Marshal(store)
	assert.NoError(t, err)
	err = os.WriteFile(cacheFile, data, 0644)
	assert.NoError(t, err)

	var loadedStore todoist.Store
	err = ReadCache(cacheFile, &loadedStore)

	assert.Error(t, err)
	assert.True(t, errors.Is(err, ErrCacheValidationError))
	assert.Contains(t, err.Error(), "missing sync token")
}

func TestReadCache_Success(t *testing.T) {
	tmpDir := t.TempDir()
	cacheFile := filepath.Join(tmpDir, "cache.json")

	// Create a valid cache with all required fields
	store := &todoist.Store{
		CacheVersion: todoist.CacheVersion,
		SyncToken:    "test_sync_token",
		Projects:     todoist.Projects{},
		Items:        todoist.Items{},
		Labels:       todoist.Labels{},
		Sections:     todoist.Sections{},
	}
	data, err := json.Marshal(store)
	assert.NoError(t, err)
	err = os.WriteFile(cacheFile, data, 0644)
	assert.NoError(t, err)

	var loadedStore todoist.Store
	err = ReadCache(cacheFile, &loadedStore)

	assert.NoError(t, err)
	assert.Equal(t, todoist.CacheVersion, loadedStore.CacheVersion)
	assert.Equal(t, "test_sync_token", loadedStore.SyncToken)
}

func TestWriteCache_SetsSyncTimestamp(t *testing.T) {
	tmpDir := t.TempDir()
	cacheFile := filepath.Join(tmpDir, "cache.json")

	store := &todoist.Store{
		SyncToken: "test_token",
		Projects:  todoist.Projects{},
	}

	beforeWrite := time.Now().UTC()
	err := WriteCache(cacheFile, store)
	afterWrite := time.Now().UTC()

	assert.NoError(t, err)

	// Verify timestamp was set
	assert.False(t, store.SyncTimestamp.IsZero())
	assert.True(t, store.SyncTimestamp.After(beforeWrite) || store.SyncTimestamp.Equal(beforeWrite))
	assert.True(t, store.SyncTimestamp.Before(afterWrite) || store.SyncTimestamp.Equal(afterWrite))
}

func TestWriteCache_SetsVersion(t *testing.T) {
	tmpDir := t.TempDir()
	cacheFile := filepath.Join(tmpDir, "cache.json")

	store := &todoist.Store{
		CacheVersion: "", // Empty initially
		SyncToken:    "test_token",
		Projects:     todoist.Projects{},
	}

	err := WriteCache(cacheFile, store)
	assert.NoError(t, err)

	// Verify version was set
	assert.Equal(t, todoist.CacheVersion, store.CacheVersion)

	// Verify written file has correct version
	data, err := os.ReadFile(cacheFile)
	assert.NoError(t, err)

	var loadedStore todoist.Store
	err = json.Unmarshal(data, &loadedStore)
	assert.NoError(t, err)
	assert.Equal(t, todoist.CacheVersion, loadedStore.CacheVersion)
}

func TestValidateCache_ValidStore(t *testing.T) {
	store := &todoist.Store{
		SyncToken: "valid_token",
		Projects:  todoist.Projects{},
		Items:     todoist.Items{},
		Labels:    todoist.Labels{},
		Sections:  todoist.Sections{},
	}

	err := validateCache(store)
	assert.NoError(t, err)
}

func TestValidateCache_EmptySyncToken(t *testing.T) {
	store := &todoist.Store{
		SyncToken: "",
		Projects:  todoist.Projects{},
	}

	err := validateCache(store)
	assert.Error(t, err)
	assert.True(t, errors.Is(err, ErrCacheValidationError))
}

func TestValidateCache_NilProjects(t *testing.T) {
	store := &todoist.Store{
		SyncToken: "valid_token",
		Projects:  nil,
	}

	err := validateCache(store)
	assert.Error(t, err)
	assert.True(t, errors.Is(err, ErrCacheValidationError))
}

func TestStore_SyncTimestamp_Serialization(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second) // Truncate for comparison

	store := &todoist.Store{
		CacheVersion:  todoist.CacheVersion,
		SyncTimestamp: now,
		SyncToken:     "test_token",
		Projects:      todoist.Projects{},
	}

	// Serialize
	data, err := json.Marshal(store)
	assert.NoError(t, err)

	// Deserialize
	var loadedStore todoist.Store
	err = json.Unmarshal(data, &loadedStore)
	assert.NoError(t, err)

	// Compare timestamps
	assert.True(t, loadedStore.SyncTimestamp.Equal(now))
}
