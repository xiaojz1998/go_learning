package main

import (
	"path/filepath"
	"testing"

	"github.com/xiaojz1998/go_learning/lessons/07-storage/store"
)

func TestFileStore(t *testing.T) {
	fs, err := store.NewFileStore(filepath.Join(t.TempDir(), "notes.json"))
	if err != nil {
		t.Fatalf("NewFileStore() error = %v", err)
	}

	if err := fs.Add(store.Note{Title: "go", Body: "modules"}); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	if got := fs.List(); len(got) != 1 || got[0].Title != "go" {
		t.Fatalf("List() = %+v", got)
	}
}
