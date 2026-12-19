package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

type Type string

const (
	PHP Type = "php"
	Node Type = "node"
	Bun Type = "bun"
)

type Project struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Type Type `json:"type"`
	Path string `json:"path"`
	EntryDir string `json:"entry_dir"`
	Port int `json:"port"`
	Command string `json:"command"`
	AutoStart bool `json:"auto_start"`
}

func (p *Project) Normalize() error {
	p.Name = strings.TrimSpace(p.Name)
	p.Path = strings.TrimSpace(p.Path)
	if p.Name == "" { return errors.New("project name is required") }
	if p.Path == "" { return errors.New("project path is required") }
	abs, err := filepath.Abs(p.Path); if err != nil { return err }; p.Path = abs
	info, err := os.Stat(p.Path); if err != nil { return fmt.Errorf("project path: %w", err) }; if !info.IsDir() { return errors.New("project path must be a directory") }
	switch p.Type { case PHP, Node, Bun: default: return errors.New("unsupported project type") }
	if p.Port < 1 || p.Port > 65535 { return errors.New("port must be between 1 and 65535") }
	if p.EntryDir != "" {
		entry := filepath.Clean(p.EntryDir)
		if filepath.IsAbs(entry) || entry == ".." || strings.HasPrefix(entry, ".."+string(filepath.Separator)) { return errors.New("entry directory must stay inside the project directory") }
		p.EntryDir = entry
	}
	if p.Type == PHP && p.EntryDir == "" { p.EntryDir = "public" }
	if p.Type != PHP && strings.TrimSpace(p.Command) == "" { return errors.New("a start command is required for Node and Bun projects") }
	if p.ID == "" { p.ID = uuid.NewString() }
	return nil
}
