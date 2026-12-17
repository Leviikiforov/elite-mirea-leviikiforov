package persistence

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"example.com/go-practice-01/project-05/internal/tasks"
)

// Load reads the state from a file.
func Load(path string) (tasks.State, error) {
	// 1. Read the file.
	data, err := os.ReadFile(path)
	if err != nil {
		// 2. If the file does not exist, return an empty state.
		if errors.Is(err, os.ErrNotExist) {
			return tasks.State{NextID: 1}, nil
		}
		// 3. Do not mask other read errors.
		return tasks.State{}, fmt.Errorf("read state file %q: %w", path, err)
	}

	// 4. Decode bytes into tasks.State with DisallowUnknownFields.
	var state tasks.State
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()

	if err := dec.Decode(&state); err != nil {
		return tasks.State{}, fmt.Errorf("decode state file %q: %w", path, err)
	}

	// 5. Ensure the file contains exactly one JSON document.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return tasks.State{}, fmt.Errorf("state file %q contains extra data after JSON document", path)
	}

	// 6. Validate the state via Restore.
	if err := tasks.NewMemoryStore().Restore(state); err != nil {
		return tasks.State{}, fmt.Errorf("validate state file %q: %w", path, err)
	}

	return state, nil
}

// Save writes the state to a file atomically.
func Save(path string, state tasks.State) error {
	// 1. Validate the state before writing.
	if err := tasks.NewMemoryStore().Restore(state); err != nil {
		return fmt.Errorf("validate state before save: %w", err)
	}

	// 2. Marshal the state to JSON with indentation and add a newline.
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal state: %w", err)
	}
	data = append(data, '\n')

	// 3. Create a temporary file in the same directory as the target.
	tmpFile, err := os.CreateTemp(filepath.Dir(path), ".tasks-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}

	// Ensure the temporary file is removed on error.
	defer func() {
		tmpFile.Close()
		os.Remove(tmpFile.Name())
	}()

	// 4. Write bytes and check for Write, Sync, Close errors.
	if _, err := tmpFile.Write(data); err != nil {
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmpFile.Sync(); err != nil {
		return fmt.Errorf("sync temp file: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}

	// 5. Replace the target file atomically.
	if err := os.Rename(tmpFile.Name(), path); err != nil {
		return fmt.Errorf("replace state file %q: %w", path, err)
	}

	return nil
}
