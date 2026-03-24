package store

import (
	"encoding/json"
	"os"
	"slices"
	"sync"
)

type Note struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type FileStore struct {
	mu    sync.RWMutex
	path  string
	notes []Note
}

func NewFileStore(path string) (*FileStore, error) {
	store := &FileStore{path: path}
	if err := store.load(); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *FileStore) Add(note Note) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.notes = append(s.notes, note)
	return s.persist()
}

func (s *FileStore) List() []Note {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.notes)
}

func (s *FileStore) load() error {
	data, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, &s.notes)
}

func (s *FileStore) persist() error {
	data, err := json.MarshalIndent(s.notes, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o644)
}
