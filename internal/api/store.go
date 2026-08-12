package api

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Record is a generic persisted record with an ID and type.
type Record struct {
	ID      string            `json:"id"`
	Kind    string            `json:"kind"`
	Payload json.RawMessage   `json:"payload"`
	Meta    map[string]string `json:"meta,omitempty"`
}

// Store is the persistence interface for MIOS records.
type Store interface {
	Save(id, kind string, payload interface{}, meta map[string]string) error
	Get(id string, out interface{}) error
	GetByKind(kind string) ([]Record, error)
}

// FileStore persists records as JSON files under a data directory.
type FileStore struct {
	mu   sync.RWMutex
	root string
}

// NewFileStore creates a new file-based store.
func NewFileStore(root string) (*FileStore, error) {
	if err := os.MkdirAll(root, 0755); err != nil {
		return nil, fmt.Errorf("data directory could not be created: %w", err)
	}
	return &FileStore{root: root}, nil
}

// Save persists a record to a JSON file.
func (s *FileStore) Save(id, kind string, payload interface{}, meta map[string]string) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("payload marshal: %w", err)
	}

	r := Record{ID: id, Kind: kind, Payload: data, Meta: meta}

	path := s.path(id, kind)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("record file create: %w", err)
	}
	defer file.Close()

	enc := json.NewEncoder(file)
	enc.SetIndent("", "  ")
	if err := enc.Encode(r); err != nil {
		return fmt.Errorf("record encode: %w", err)
	}
	return nil
}

// Get loads a record and decodes its payload into out.
func (s *FileStore) Get(id string, out interface{}) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	matches, err := filepath.Glob(filepath.Join(s.root, "*", id+".json"))
	if err != nil {
		return err
	}
	if len(matches) == 0 {
		return fmt.Errorf("record not found: %s", id)
	}

	data, err := os.ReadFile(matches[0])
	if err != nil {
		return err
	}

	var r Record
	if err := json.Unmarshal(data, &r); err != nil {
		return err
	}

	if out != nil {
		if err := json.Unmarshal(r.Payload, out); err != nil {
			return err
		}
	}
	return nil
}

// GetByKind returns all records of a given kind.
func (s *FileStore) GetByKind(kind string) ([]Record, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	dir := filepath.Join(s.root, kind)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var out []Record
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var r Record
		if err := json.Unmarshal(data, &r); err != nil {
			continue
		}
		out = append(out, r)
	}
	return out, nil
}

func (s *FileStore) path(id, kind string) string {
	return filepath.Join(s.root, kind, id+".json")
}
