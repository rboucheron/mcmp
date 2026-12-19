package process

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os/exec"
	"regexp"
	"strconv"
	"sync"
	"syscall"
	"time"
)

type State string

const (
	Stopped  State = "stopped"
	Starting State = "starting"
	Running  State = "running"
)

const (
	stopGracePeriod = 8 * time.Second
	readyTimeout    = 90 * time.Second
)

var ErrAlreadyRunning = errors.New("déjà démarré")

// Spec describes how to launch a process.
type Spec struct {
	Name      string
	Args      []string
	Dir       string
	Env       []string
	ReadyPort int // the process is "running" once this TCP port answers; 0 = immediately
}

type Status struct {
	State     State  `json:"state"`
	Error     string `json:"error"`
	PID       int    `json:"pid"`
	StartedAt int64  `json:"startedAt"`
}

// Process supervises one child process: start, stop, logs and state.
type Process struct {
	source  string
	logs    *LogBuffer
	onLog   func(LogLine)
	onState func()

	mu        sync.Mutex
	cmd       *exec.Cmd
	state     State
	lastErr   string
	startedAt time.Time
	done      chan struct{}
	stopping  bool
}

func New(source string, logs *LogBuffer, onLog func(LogLine), onState func()) *Process {
	return &Process{source: source, logs: logs, onLog: onLog, onState: onState, state: Stopped}
}

func (p *Process) Status() Status {
	p.mu.Lock()
	defer p.mu.Unlock()
	s := Status{State: p.state, Error: p.lastErr}
	if p.cmd != nil && p.cmd.Process != nil && p.state != Stopped {
		s.PID = p.cmd.Process.Pid
		s.StartedAt = p.startedAt.UnixMilli()
	}
	return s
}

func (p *Process) Start(spec Spec) error {
	p.mu.Lock()
	if p.state != Stopped {
		p.mu.Unlock()
		return ErrAlreadyRunning
	}

	cmd := exec.Command(spec.Name, spec.Args...)
	cmd.Dir = spec.Dir
	cmd.Env = spec.Env
	// Own process group: Stop() can then kill the whole tree (npm → node → vite…).
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		p.mu.Unlock()
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		p.mu.Unlock()
		return err
	}
	if err := cmd.Start(); err != nil {
		p.lastErr = err.Error()
		p.mu.Unlock()
		p.System("Impossible de démarrer : " + err.Error())
		p.onState()
		return err
	}

	p.cmd = cmd
	p.done = make(chan struct{})
	p.stopping = false
	p.lastErr = ""
	p.startedAt = time.Now()
	if spec.ReadyPort > 0 {
		p.state = Starting
	} else {
		p.state = Running
	}
	done := p.done
	p.mu.Unlock()

	p.System(fmt.Sprintf("$ %s %s  (pid %d)", spec.Name, joinArgs(spec.Args), cmd.Process.Pid))
	p.onState()

	var wg sync.WaitGroup
	wg.Add(2)
	go p.pump(stdout, "stdout", &wg)
	go p.pump(stderr, "stderr", &wg)

	go func() {
		wg.Wait()
		waitErr := cmd.Wait()

		p.mu.Lock()
		wasStopping := p.stopping
		p.state = Stopped
		if waitErr != nil && !wasStopping {
			p.lastErr = "Arrêt inattendu : " + waitErr.Error()
		}
		close(done)
		p.mu.Unlock()

		if wasStopping {
			p.System("Arrêté.")
		} else {
			p.System("Le processus s'est terminé (" + exitText(waitErr) + ").")
		}
		p.onState()
	}()

	if spec.ReadyPort > 0 {
		go p.waitReady(spec.ReadyPort, done)
	}
	return nil
}

func (p *Process) Stop() {
	p.mu.Lock()
	if p.state == Stopped || p.cmd == nil || p.cmd.Process == nil {
		p.mu.Unlock()
		return
	}
	p.stopping = true
	pid := p.cmd.Process.Pid
	done := p.done
	p.mu.Unlock()

	_ = syscall.Kill(-pid, syscall.SIGTERM)
	select {
	case <-done:
	case <-time.After(stopGracePeriod):
		p.System("Ne répond pas, arrêt forcé.")
		_ = syscall.Kill(-pid, syscall.SIGKILL)
		<-done
	}
}

// System writes a line of our own (not the child's) in the logs.
func (p *Process) System(text string) {
	p.emit(newLine(p.source, "system", text))
}

func (p *Process) emit(l LogLine) {
	p.logs.Append(l)
	p.onLog(l)
}

func (p *Process) pump(r io.Reader, stream string, wg *sync.WaitGroup) {
	defer wg.Done()
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		p.emit(newLine(p.source, stream, ansi.ReplaceAllString(sc.Text(), "")))
	}
}

func (p *Process) waitReady(port int, done <-chan struct{}) {
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	deadline := time.Now().Add(readyTimeout)
	for time.Now().Before(deadline) {
		select {
		case <-done:
			return
		case <-time.After(300 * time.Millisecond):
		}
		conn, err := net.DialTimeout("tcp", addr, 300*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			p.markRunning()
			return
		}
	}
	p.System(fmt.Sprintf("Le port %d ne répond toujours pas.", port))
	p.markRunning()
}

func (p *Process) markRunning() {
	p.mu.Lock()
	changed := p.state == Starting
	if changed {
		p.state = Running
	}
	p.mu.Unlock()
	if changed {
		p.onState()
	}
}

var ansi = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)

func exitText(err error) string {
	if err == nil {
		return "code 0"
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return "code " + strconv.Itoa(exitErr.ExitCode())
	}
	return err.Error()
}

func joinArgs(args []string) string {
	out := ""
	for i, a := range args {
		if i > 0 {
			out += " "
		}
		out += a
	}
	return out
}
