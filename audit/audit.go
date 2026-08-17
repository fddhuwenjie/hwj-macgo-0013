package audit

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Record struct {
	Timestamp time.Time `json:"timestamp"`
	Operation string    `json:"operation"`
	Entity    string    `json:"entity"`
	EntityID  string    `json:"entity_id"`
	Detail    string    `json:"detail"`
}

type FileAuditLog struct {
	mu   sync.Mutex
	path string
	file *os.File
}

func NewFileAuditLog(dir string) *FileAuditLog {
	os.MkdirAll(dir, 0755)
	path := filepath.Join(dir, "audit.log")
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		panic(err)
	}
	return &FileAuditLog{path: path, file: f}
}

func (l *FileAuditLog) Append(ctx context.Context, rec Record) {
	l.mu.Lock()
	defer l.mu.Unlock()
	data, _ := json.Marshal(rec)
	data = append(data, '\n')
	l.file.Write(data)
}

func (l *FileAuditLog) Read(ctx context.Context, limit int) ([]Record, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.file.Sync()
	data, err := os.ReadFile(l.path)
	if err != nil {
		return nil, err
	}
	lines := splitLines(string(data))
	if len(lines) > limit {
		lines = lines[len(lines)-limit:]
	}
	var records []Record
	for _, line := range lines {
		if line == "" {
			continue
		}
		var rec Record
		if err := json.Unmarshal([]byte(line), &rec); err == nil {
			records = append(records, rec)
		}
	}
	return records, nil
}

func splitLines(s string) []string {
	var res []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			res = append(res, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		res = append(res, s[start:])
	}
	return res
}
