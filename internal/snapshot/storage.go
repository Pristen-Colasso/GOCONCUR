package snapshot

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Save writes the snapshot to disk as a JSON file.
func Save(dir string, s *Snapshot) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("ensure storage dir: %w", err)
	}

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal snapshot: %w", err)
	}

	path := filepath.Join(dir, s.ID+".json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write snapshot file: %w", err)
	}

	return nil
}

// Load reads a snapshot from disk by its ID.
func Load(dir string, id string) (*Snapshot, error) {
	path := filepath.Join(dir, id+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("snapshot %q not found", id)
		}
		return nil, fmt.Errorf("read snapshot file: %w", err)
	}

	var s Snapshot
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("unmarshal snapshot: %w", err)
	}

	return &s, nil
}

// List returns a summary of all saved snapshots, sorted by timestamp (newest first).
func List(dir string) ([]SnapshotSummary, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("ensure storage dir: %w", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read storage dir: %w", err)
	}

	var summaries []SnapshotSummary
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue // Skip unreadable files
		}

		var s Snapshot
		if err := json.Unmarshal(data, &s); err != nil {
			continue // Skip malformed files
		}

		summary := SnapshotSummary{
			ID:        s.ID,
			Timestamp: s.Timestamp,
			GoVersion: s.Application.GoVersion,
		}
		if s.Runtime != nil {
			summary.GoroutinesTotal = s.Runtime.GoroutinesTotal
		}

		summaries = append(summaries, summary)
	}

	// Sort newest first
	sort.Slice(summaries, func(i, j int) bool {
		return summaries[i].Timestamp.After(summaries[j].Timestamp)
	})

	return summaries, nil
}
