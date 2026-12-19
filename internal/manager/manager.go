package manager

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"mcmp/internal/process"
	"mcmp/internal/project"
)

type Manager struct { mu sync.RWMutex; processes map[string]*process.Process; buffers map[string]*process.LogBuffer; onLog func(process.LogLine); onState func() }
func New(onLog func(process.LogLine), onState func()) *Manager {
	return &Manager{processes:map[string]*process.Process{},buffers:map[string]*process.LogBuffer{},onLog:onLog,onState:onState}
}
func (m *Manager) get(p project.Project) *process.Process {
	m.mu.Lock(); defer m.mu.Unlock()
	if proc:=m.processes[p.ID]; proc!=nil { return proc }
	buf:=process.NewLogBuffer(500); proc:=process.New(p.ID,buf,m.onLog,m.onState)
	m.processes[p.ID]=proc; m.buffers[p.ID]=buf; return proc
}
func userPath() string {
	parts:=[]string{os.Getenv("PATH"),"/opt/homebrew/bin","/usr/local/bin","/opt/homebrew/sbin","/usr/local/sbin"}
	return strings.Join(parts, string(os.PathListSeparator))
}
func (m *Manager) Start(p project.Project) error {
	proc:=m.get(p)
	spec:=process.Spec{Dir:p.Path,Env:append(os.Environ(),"PATH="+userPath()),ReadyPort:p.Port}
	switch p.Type {
	case project.PHP:
		root:=p.Path
		if p.EntryDir!="" { root=filepath.Join(root,p.EntryDir) }
		if franken,err:=exec.LookPath("frankenphp"); err==nil {
			spec.Name=franken; spec.Args=[]string{"php-server","--listen",fmt.Sprintf("127.0.0.1:%d",p.Port),"--root",root}
		} else if php,err:=exec.LookPath("php"); err==nil {
			spec.Name=php; spec.Args=[]string{"-S",fmt.Sprintf("127.0.0.1:%d",p.Port),"-t",root}
		} else { return errors.New("neither frankenphp nor php was found in PATH") }
	case project.Node, project.Bun:
		spec.Name="sh"; spec.Args=[]string{"-lc",p.Command}
	default: return errors.New("unsupported project type")
	}
	return proc.Start(spec)
}
func (m *Manager) Stop(id string) error {
	m.mu.RLock(); proc:=m.processes[id]; m.mu.RUnlock()
	if proc==nil { return nil }; proc.Stop(); return nil
}
func (m *Manager) Status(id string) process.Status {
	m.mu.RLock(); proc:=m.processes[id]; m.mu.RUnlock()
	if proc==nil { return process.Status{State:process.Stopped} }; return proc.Status()
}
func (m *Manager) Logs(id string) []process.LogLine {
	m.mu.RLock(); buf:=m.buffers[id]; m.mu.RUnlock()
	if buf==nil { return []process.LogLine{} }; return buf.Snapshot()
}
func (m *Manager) ClearLogs(id string) { m.mu.RLock(); buf:=m.buffers[id]; m.mu.RUnlock(); if buf!=nil { buf.Clear() } }
func (m *Manager) StopAll() {
	m.mu.RLock(); all:=make([]*process.Process,0,len(m.processes)); for _,p:=range m.processes { all=append(all,p) }; m.mu.RUnlock()
	for _,p:=range all { p.Stop() }
}
