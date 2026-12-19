package services

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type MySQL struct { service string }
func NewMySQL(service string) *MySQL {
	if strings.TrimSpace(service) == "" { service = "mysql" }
	return &MySQL{service: service}
}
func (m *MySQL) brewPath() (string, error) {
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == "" { continue }
		path := filepath.Join(dir, "brew")
		if info, err := os.Stat(path); err == nil && !info.IsDir() && info.Mode()&0111 != 0 { return path, nil }
	}
	for _, path := range []string{"/opt/homebrew/bin/brew", "/usr/local/bin/brew"} {
		if info, err := os.Stat(path); err == nil && !info.IsDir() && info.Mode()&0111 != 0 { return path, nil }
	}
	return "", errors.New("Homebrew is not installed")
}
func (m *MySQL) Status() string {
	brew, err := m.brewPath()
	if err != nil { return "not_installed" }
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, brew, "services", "list", "--json").Output()
	if err != nil { return "not_installed" }
	var services []struct { Name string `json:"name"`; Status string `json:"status"` }
	if json.Unmarshal(out, &services) != nil { return "not_installed" }
	for _, service := range services {
		if service.Name == m.service {
			if service.Status == "started" { return "running" }
			return "stopped"
		}
	}
	return "not_installed"
}
func (m *MySQL) Toggle(start bool) error {
	brew, err := m.brewPath()
	if err != nil { return err }
	action := "stop"
	if start { action = "start" }
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, brew, "services", action, m.service).CombinedOutput()
	if err != nil { return errors.New(strings.TrimSpace(string(out)) + ": " + err.Error()) }
	return nil
}
