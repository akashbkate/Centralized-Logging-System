package services

import (
	"encoding/json"
	"os"
	"sync"
)

type Stored struct {
	Timestamp     string `json:"timestamp"`
	EventCategory string `json:"event.category"`
	EventSource   string `json:"event.source.type"`
	Username      string `json:"username"`
	Hostname      string `json:"hostname"`
	Severity      string `json:"severity"`
	RawMessage    string `json:"raw.message"`
	IsBlacklisted bool   `json:"is.blacklisted"`
	Level         string `json:"level"`
}

type Storage interface {
	Save(s Stored) error
	Query(filters map[string]string, limit int, sortBy string) ([]Stored, error)
}

type FileStore struct {
	Mu   sync.Mutex
	file *os.File
	All  []Stored
}

func NewFileStore(path string) (*FileStore, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}
	fs := &FileStore{file: f}
	stat, _ := f.Stat()
	if stat.Size() > 0 {
		f.Seek(0, 0)
		dec := json.NewDecoder(f)
		for {
			var s Stored
			if err := dec.Decode(&s); err != nil {
				break
			}
			fs.All = append(fs.All, s)
		}
	}
	return fs, nil
}

func (f *FileStore) Save(s Stored) error {
	f.Mu.Lock()
	defer f.Mu.Unlock()
	b, _ := json.Marshal(s)
	if _, err := f.file.Write(append(b, '\n')); err != nil {
		return err
	}
	f.All = append(f.All, s)
	return nil
}

func (f *FileStore) Query(filters map[string]string, limit int, sortBy string) ([]Stored, error) {
	f.Mu.Lock()
	defer f.Mu.Unlock()
	out := []Stored{}
	for _, s := range f.All {
		if matchesFilters(s, filters) {
			out = append(out, s)
		}
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func matchesFilters(s Stored, filters map[string]string) bool {
	for k, v := range filters {
		switch k {
		case "service":
			if s.EventCategory != v && s.EventSource != v {
				return false
			}
		case "level":
			if s.Severity != v {
				return false
			}
		case "username":
			if s.Username != v {
				return false
			}
		case "is.blacklisted":
			want := (v == "true")
			if s.IsBlacklisted != want {
				return false
			}
		}
	}
	return true
}
