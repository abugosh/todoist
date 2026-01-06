package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	todoist "github.com/sachaos/todoist/lib"
)

// Cache-specific errors for distinguishing failure modes
var (
	ErrCacheVersionMismatch = errors.New("cache version mismatch - requires fresh sync")
	ErrCacheParseError      = errors.New("cache file corrupted or invalid JSON")
	ErrCacheReadError       = errors.New("unable to read cache file")
	ErrCacheValidationError = errors.New("cache missing critical data")
)

func LoadCache(filename string, s *todoist.Store) error {
	err := ReadCache(filename, s)
	if err != nil {
		// Any read error triggers a fresh cache write
		// The caller will trigger a sync to populate the store
		if writeErr := WriteCache(cachePath, s); writeErr != nil {
			return fmt.Errorf("cache read failed (%w) and could not write new cache: %v", err, writeErr)
		}
	}
	return nil
}

func ReadCache(filename string, s *todoist.Store) error {
	// Attempt to read the file
	jsonString, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%w: file does not exist", ErrCacheReadError)
		}
		return fmt.Errorf("%w: %v", ErrCacheReadError, err)
	}

	// Attempt to parse JSON
	err = json.Unmarshal(jsonString, &s)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrCacheParseError, err)
	}

	// Check cache version - if mismatch, force a fresh sync
	if s.CacheVersion != todoist.CacheVersion {
		return fmt.Errorf("%w: found %q, expected %q",
			ErrCacheVersionMismatch, s.CacheVersion, todoist.CacheVersion)
	}

	// Validate critical fields
	if err := validateCache(s); err != nil {
		return err
	}

	s.ConstructItemTree()
	return nil
}

// validateCache verifies that critical cache fields are present and valid
func validateCache(s *todoist.Store) error {
	// SyncToken is critical - without it we cannot do incremental syncs
	if s.SyncToken == "" {
		return fmt.Errorf("%w: missing sync token", ErrCacheValidationError)
	}

	// All collection slices must be initialized to avoid NPEs during iteration
	if s.Projects == nil {
		return fmt.Errorf("%w: projects not initialized", ErrCacheValidationError)
	}
	if s.Items == nil {
		return fmt.Errorf("%w: items not initialized", ErrCacheValidationError)
	}
	if s.Labels == nil {
		return fmt.Errorf("%w: labels not initialized", ErrCacheValidationError)
	}
	if s.Sections == nil {
		return fmt.Errorf("%w: sections not initialized", ErrCacheValidationError)
	}

	return nil
}

func WriteCache(filename string, s *todoist.Store) error {
	// Set the cache version and timestamp before writing
	s.CacheVersion = todoist.CacheVersion
	s.SyncTimestamp = time.Now().UTC()

	buf, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to serialize cache: %w", err)
	}
	err = AssureExists(filename)
	if err != nil {
		return err
	}
	err2 := os.WriteFile(filename, buf, os.ModePerm)
	if err2 != nil {
		return fmt.Errorf("couldn't write to cache file %s: %w", filename, err2)
	}
	return nil
}
