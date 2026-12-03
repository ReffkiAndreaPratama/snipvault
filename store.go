package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Snippet is a saved code snippet.
type Snippet struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Language  string    `json:"language,omitempty"`
	Tags      []string  `json:"tags,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Store persists snippets as JSON.
type Store struct {
	mu   sync.RWMutex
	path string
	data []Snippet
	key  []byte // if set, file is AES-GCM encrypted
}

func NewStore(path string) *Store {
	s := &Store{path: path}
	if k := os.Getenv("SNIPVAULT_KEY"); k != "" {
		h := sha256.Sum256([]byte(k))
		s.key = h[:]
	}
	s.load()
	return s
}

func defaultPath() string {
	if p := os.Getenv("SNIPVAULT_HOME"); p != "" {
		return filepath.Join(p, "snippets.json")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".snipvault", "snippets.json")
}

func (s *Store) load() {
	b, err := os.ReadFile(s.path)
	if err != nil {
		s.data = nil
		return
	}
	if len(s.key) > 0 {
		if dec, err := decrypt(b, s.key); err == nil { b = dec } else { s.data = nil; return }
	}
	_ = json.Unmarshal(b, &s.data)
}

func (s *Store) save() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(s.data, "", "  ")
	if len(s.key) > 0 {
		enc, err := encrypt(b, s.key)
		if err != nil { return err }
		b = enc
	}
	return os.WriteFile(s.path, b, 0o644)
}

func (s *Store) List() []Snippet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := append([]Snippet{}, s.data...)
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out
}

func (s *Store) Get(id string) (Snippet, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, sn := range s.data {
		if sn.ID == id {
			return sn, true
		}
	}
	return Snippet{}, false
}

func (s *Store) Import(snips []Snippet) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = append(s.data, snips...)
	return s.save()
}

func (s *Store) Add(sn Snippet) (Snippet, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	sn.ID = newID(s.data)
	sn.CreatedAt = now
	sn.UpdatedAt = now
	s.data = append(s.data, sn)
	if err := s.save(); err != nil {
		return Snippet{}, err
	}
	return sn, nil
}

func (s *Store) Update(id string, mutate func(*Snippet)) (Snippet, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.data {
		if s.data[i].ID == id {
			mutate(&s.data[i])
			s.data[i].UpdatedAt = time.Now()
			if err := s.save(); err != nil {
				return Snippet{}, err
			}
			return s.data[i], nil
		}
	}
	return Snippet{}, fmt.Errorf("snippet not found: %s", id)
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.data {
		if s.data[i].ID == id {
			s.data = append(s.data[:i], s.data[i+1:]...)
			return s.save()
		}
	}
	return fmt.Errorf("snippet not found: %s", id)
}

// Search filters by substring over title/content/tags/language.
func (s *Store) Search(query string, lang string, tag string) []Snippet {
	q := strings.ToLower(strings.TrimSpace(query))
	var out []Snippet
	for _, sn := range s.List() {
		if lang != "" && !strings.EqualFold(sn.Language, lang) {
			continue
		}
		if tag != "" && !hasTag(sn.Tags, tag) {
			continue
		}
		if q == "" ||
			strings.Contains(strings.ToLower(sn.Title), q) ||
			strings.Contains(strings.ToLower(sn.Content), q) ||
			strings.Contains(strings.ToLower(sn.Language), q) ||
			tagContains(sn.Tags, q) {
			out = append(out, sn)
		}
	}
	return out
}

func hasTag(tags []string, tag string) bool {
	for _, t := range tags {
		if strings.EqualFold(t, tag) {
			return true
		}
	}
	return false
}

func tagContains(tags []string, q string) bool {
	for _, t := range tags {
		if strings.Contains(strings.ToLower(t), q) {
			return true
		}
	}
	return false
}

func (s *Store) Tags() []string {
	set := map[string]bool{}
	for _, sn := range s.List() {
		for _, t := range sn.Tags {
			set[t] = true
		}
	}
	var out []string
	for t := range set {
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}

func newID(existing []Snippet) string {
	n := len(existing) + 1
	for {
		id := fmt.Sprintf("snip-%04d", n)
		taken := false
		for _, sn := range existing {
			if sn.ID == id {
				taken = true
				break
			}
		}
		if !taken {
			return id
		}
		n++
	}
}

func parseTags(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	for _, t := range strings.Split(s, ",") {
		t = strings.TrimSpace(t)
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

func encrypt(plain, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil { return nil, err }
	gcm, err := cipher.NewGCM(block)
	if err != nil { return nil, err }
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil { return nil, err }
	return gcm.Seal(nonce, nonce, plain, nil), nil
}

func decrypt(ciphertext, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil { return nil, err }
	gcm, err := cipher.NewGCM(block)
	if err != nil { return nil, err }
	if len(ciphertext) < gcm.NonceSize() { return nil, fmt.Errorf("ciphertext too short") }
	nonce, ct := ciphertext[:gcm.NonceSize()], ciphertext[gcm.NonceSize():]
	return gcm.Open(nil, nonce, ct, nil)
}
