package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"mcmp/internal/manager"
	"mcmp/internal/process"
	"mcmp/internal/project"
	"mcmp/internal/services"
	"mcmp/internal/store"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx context.Context
	store *store.Store
	manager *manager.Manager
	mysql *services.MySQL
}

func NewApp() *App { return &App{} }

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	s, err := store.New()
	if err != nil { runtime.LogError(ctx, err.Error()); return }
	a.store = s
	a.manager = manager.New(
		func(line process.LogLine) { runtime.EventsEmit(a.ctx, "project:log", line) },
		func() { runtime.EventsEmit(a.ctx, "project:state") },
	)
	a.mysql = services.NewMySQL("mysql")
	for _, p := range s.Projects() {
		if p.AutoStart {
			if err := a.manager.Start(p); err != nil { runtime.LogError(ctx, fmt.Sprintf("auto-start %s: %v", p.Name, err)) }
		}
	}
}

func (a *App) shutdown(ctx context.Context) {
	if a.manager != nil { a.manager.StopAll() }
}

func (a *App) ready() error {
	if a.store == nil { return errors.New("application storage is not ready") }
	return nil
}
func (a *App) GetProjects() ([]project.Project, error) {
	if err := a.ready(); err != nil { return nil, err }
	return a.store.Projects(), nil
}
func (a *App) SaveProject(p project.Project) (project.Project, error) {
	if err := a.ready(); err != nil { return p, err }
	if err := p.Normalize(); err != nil { return p, err }
	for _, existing := range a.store.Projects() {
		if existing.ID != p.ID && existing.Port == p.Port { return p, fmt.Errorf("port %d is already assigned to %s", p.Port, existing.Name) }
	}
	return a.store.Save(p)
}
func (a *App) DeleteProject(id string) error {
	if err := a.ready(); err != nil { return err }
	if a.manager != nil { _ = a.manager.Stop(id) }
	return a.store.Delete(id)
}
func (a *App) SelectDirectory() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "Choose a project directory"})
}
func (a *App) StartProject(id string) error {
	if err := a.ready(); err != nil { return err }
	for _, p := range a.store.Projects() {
		if p.ID == id {
			if a.manager == nil { return errors.New("process manager is not ready") }
			return a.manager.Start(p)
		}
	}
	return os.ErrNotExist
}
func (a *App) StopProject(id string) error {
	if a.manager == nil { return nil }
	return a.manager.Stop(id)
}
func (a *App) GetProjectStatus(id string) process.Status {
	if a.manager == nil { return process.Status{State: process.Stopped} }
	return a.manager.Status(id)
}
func (a *App) GetProjectLogs(id string) []process.LogLine {
	if a.manager == nil { return []process.LogLine{} }
	return a.manager.Logs(id)
}
func (a *App) ClearProjectLogs(id string) {
	if a.manager != nil { a.manager.ClearLogs(id) }
}
func (a *App) GetMySQLStatus() string {
	if a.mysql == nil { return "not_installed" }
	return a.mysql.Status()
}
func (a *App) ToggleMySQL(start bool) error {
	if a.mysql == nil { return errors.New("MySQL service is not ready") }
	return a.mysql.Toggle(start)
}
func (a *App) OpenInBrowser(raw string) error {
	if !strings.HasPrefix(raw, "http://localhost:") && !strings.HasPrefix(raw, "http://127.0.0.1:") {
		return errors.New("only localhost URLs can be opened")
	}
	return exec.Command("open", raw).Start()
}
func (a *App) OpenProjectFolder(path string) error {
	return exec.Command("open", path).Start()
}
func (a *App) OpenInEditor(path string) error {
	return exec.Command("open", "-a", "Visual Studio Code", path).Start()
}
