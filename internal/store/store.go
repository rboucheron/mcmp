package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"mcmp/internal/project"
)

type MySQLConfig struct { ServiceName string `json:"service_name"` }
type Config struct {
	MySQL MySQLConfig `json:"mysql"`
	Projects []project.Project `json:"projects"`
}
type Store struct { mu sync.RWMutex; path string; data Config }

func New() (*Store, error) {
	dir, err := os.UserConfigDir(); if err != nil { return nil, err }
	dir = filepath.Join(dir, "LocalDevManager")
	if err := os.MkdirAll(dir, 0700); err != nil { return nil, err }
	s := &Store{path: filepath.Join(dir, "projects.json"), data: Config{MySQL: MySQLConfig{ServiceName:"mysql"}, Projects: []project.Project{}}}
	if err := s.load(); err != nil { return nil, err }
	return s, nil
}
func (s *Store) load() error {
	raw, err := os.ReadFile(s.path); if errors.Is(err, os.ErrNotExist) { return s.persist() }; if err != nil { return err }
	if err := json.Unmarshal(raw, &s.data); err != nil { return err }
	if s.data.MySQL.ServiceName == "" { s.data.MySQL.ServiceName = "mysql" }
	if s.data.Projects == nil { s.data.Projects = []project.Project{} }
	return nil
}
func (s *Store) persist() error {
	raw, err := json.MarshalIndent(s.data, "", "  "); if err != nil { return err }
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0600); err != nil { return err }
	return os.Rename(tmp, s.path)
}
func (s *Store) Projects() []project.Project {
	s.mu.RLock(); defer s.mu.RUnlock()
	out := make([]project.Project, len(s.data.Projects)); copy(out, s.data.Projects); return out
}
func (s *Store) Save(p project.Project) (project.Project, error) {
	s.mu.Lock(); defer s.mu.Unlock()
	for i, existing := range s.data.Projects { if existing.ID == p.ID { s.data.Projects[i] = p; return p, s.persist() } }
	s.data.Projects = append(s.data.Projects, p); return p, s.persist()
}
func (s *Store) Delete(id string) error {
	s.mu.Lock(); defer s.mu.Unlock()
	for i, p := range s.data.Projects { if p.ID == id { s.data.Projects = append(s.data.Projects[:i], s.data.Projects[i+1:]...); return s.persist() } }
	return os.ErrNotExist
}
