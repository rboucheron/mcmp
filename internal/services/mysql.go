package services

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"
)

type MySQL struct { service string }
func NewMySQL(service string) *MySQL { if strings.TrimSpace(service)=="" { service="mysql" }; return &MySQL{service:service} }
func (m *MySQL) available() (string, error) { p, err := exec.LookPath("brew"); if err != nil { return "", err }; return p,nil }
func (m *MySQL) Status() string {
	brew, err := m.available(); if err != nil { return "not_installed" }
	ctx,cancel:=context.WithTimeout(context.Background(),4*time.Second); defer cancel()
	out,err:=exec.CommandContext(ctx,brew,"services","list","--json").Output(); if err!=nil { return "not_installed" }
	text:=strings.ToLower(string(out))
	if !strings.Contains(text,strings.ToLower(m.service)) { return "not_installed" }
	// Homebrew's JSON uses "started" for a running service.
	if strings.Contains(text,"\"status\":\"started\"") || strings.Contains(text,"\"status\": \"started\"") { return "running" }
	return "stopped"
}
func (m *MySQL) Toggle(start bool) error {
	brew,err:=m.available(); if err!=nil { return errors.New("Homebrew is not installed or not available in PATH") }
	action:="stop"; if start { action="start" }
	ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second); defer cancel()
	cmd:=exec.CommandContext(ctx,brew,"services",action,m.service)
	out,err:=cmd.CombinedOutput(); if err!=nil { return errors.New(strings.TrimSpace(string(out)) + ": " + err.Error()) }
	return nil
}
