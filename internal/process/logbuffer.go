package process

import (
	"sync"
	"time"
)

// LogLine is a single line written by a supervised process.
type LogLine struct {
	Source string `json:"source"`
	Stream string `json:"stream"` // "stdout", "stderr" or "system"
	Text   string `json:"text"`
	Time   int64  `json:"time"` // Unix milliseconds
}

// LogBuffer keeps the last N lines of a process in memory.
type LogBuffer struct {
	mu    sync.Mutex
	lines []LogLine
	max   int
}

func NewLogBuffer(max int) *LogBuffer {
	return &LogBuffer{max: max, lines: make([]LogLine, 0, max)}
}

func (b *LogBuffer) Append(l LogLine) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.lines) >= b.max {
		copy(b.lines, b.lines[1:])
		b.lines = b.lines[:len(b.lines)-1]
	}
	b.lines = append(b.lines, l)
}

func (b *LogBuffer) Snapshot() []LogLine {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]LogLine, len(b.lines))
	copy(out, b.lines)
	return out
}

func (b *LogBuffer) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lines = b.lines[:0]
}

func newLine(source, stream, text string) LogLine {
	return LogLine{Source: source, Stream: stream, Text: text, Time: time.Now().UnixMilli()}
}
