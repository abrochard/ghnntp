package storage

import (
	"encoding/json"
	"log"
	"os"
	"sync"
	"time"

	"ghnntp/gh"
)

type Store struct {
	groups   map[string]gh.Pull
	mu       sync.Mutex
	filename string
}

func New(filename string) *Store {
	s := &Store{
		groups:   map[string]gh.Pull{},
		filename: filename,
	}
	s.readFromDisk()
	return s
}

func (s *Store) Get(key string) gh.Pull {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.groups[key]
}

func (s *Store) GetAll() map[string]gh.Pull {
	return s.groups
}

func (s *Store) Save(pr gh.Pull) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.groups[pr.GroupKey()] = pr

	s.saveToDisk()
}

func (s *Store) BulkSave(prs []gh.Pull) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, pr := range prs {
		s.groups[pr.GroupKey()] = pr
	}

	s.saveToDisk()
}

func (s *Store) Clean() {
	s.mu.Lock()
	defer s.mu.Unlock()

	ng := map[string]gh.Pull{}

	for k, pr := range s.groups {
		ts, err := time.Parse(time.RFC3339, pr.UpdatedAt)
		if err != nil {
			panic(err)
		}
		if pr.State != "OPEN" && time.Since(ts) > 24*time.Hour {
			continue
		}
		ng[k] = pr
	}

	s.groups = ng

	s.saveToDisk()
}

func (s *Store) saveToDisk() {
	file, err := os.Create(s.filename)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ") // For pretty-printing
	err = encoder.Encode(s.groups)
	if err != nil {
		panic(err)
	}
}

func (s *Store) readFromDisk() {
	file, err := os.Open(s.filename)
	if err != nil {
		log.Println("error reading from disk, skipping", err)
		return
	}
	defer file.Close()

	var data map[string]gh.Pull
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&data); err != nil {
		panic(err)
	}
	s.groups = data
}
