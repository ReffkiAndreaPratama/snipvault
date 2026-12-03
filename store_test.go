package main

import (
	"os"
	"strings"
	"path/filepath"
	"testing"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	return NewStore(filepath.Join(dir, "snippets.json"))
}

func TestAddListShowSearchDelete(t *testing.T) {
	s := newTestStore(t)
	sn, err := s.Add(Snippet{Title: "hello", Content: "package main", Language: "go", Tags: []string{"demo"}})
	if err != nil {
		t.Fatal(err)
	}
	if sn.ID == "" {
		t.Fatal("no id")
	}
	if len(s.List()) != 1 {
		t.Fatal("list")
	}
	if got, ok := s.Get(sn.ID); !ok || got.Title != "hello" {
		t.Fatalf("get: %+v", got)
	}
	if len(s.Search("package", "", "")) != 1 {
		t.Fatal("search content")
	}
	if len(s.Search("", "go", "")) != 1 {
		t.Fatal("search lang")
	}
	if len(s.Search("", "", "demo")) != 1 {
		t.Fatal("search tag")
	}
	if len(s.Search("", "python", "")) != 0 {
		t.Fatal("search lang mismatch")
	}
	if !hasTag(s.Tags(), "demo") {
		t.Fatal("tags")
	}
	// update
	if _, err := s.Update(sn.ID, func(x *Snippet) { x.Title = "updated" }); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Get(sn.ID); got.Title != "updated" {
		t.Fatal("update")
	}
	// persistence
	s2 := NewStore(s.path)
	if len(s2.List()) != 1 || s2.List()[0].Title != "updated" {
		t.Fatal("persistence")
	}
	if err := s.Delete(sn.ID); err != nil {
		t.Fatal(err)
	}
	if len(s.List()) != 0 {
		t.Fatal("delete")
	}
}

func TestImport(t *testing.T) {
	s := newTestStore(t)
	if err := s.Import([]Snippet{{Title: "a"}, {Title: "b"}}); err != nil {
		t.Fatal(err)
	}
	if len(s.List()) != 2 {
		t.Fatal("import")
	}
}

func TestEncryptedStorage(t *testing.T) {
	t.Setenv("SNIPVAULT_KEY", "my-secret-key")
	dir := t.TempDir()
	path := dir + "/snippets.json"
	s := NewStore(path)
	if _, err := s.Add(Snippet{Title: "secret", Content: "classified"}); err != nil { t.Fatal(err) }
	// file should not contain plaintext
	raw, _ := readFile(path)
	if contains(string(raw), "classified") { t.Fatal("plaintext leaked in encrypted file") }
	// reopen decrypts
	s2 := NewStore(path)
	if len(s2.List()) != 1 || s2.List()[0].Content != "classified" { t.Fatal("decrypt reopen") }
}

func readFile(p string) ([]byte, error) { return os.ReadFile(p) }
func contains(s, sub string) bool { return strings.Contains(s, sub) }
