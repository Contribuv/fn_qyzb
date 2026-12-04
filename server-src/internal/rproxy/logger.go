package rproxy

import (
	"sync"
	"time"
)

// LogEntry 单条日志
type LogEntry struct {
	Time  string `json:"time"`
	Level string `json:"level"`
	Msg   string `json:"msg"`
}

// LogManager 反代日志管理器（环形缓冲，仅供管理后台查看）
type LogManager struct {
	mu   sync.RWMutex
	logs []LogEntry
	max  int
}

func NewLogManager(max int) *LogManager {
	return &LogManager{
		logs: make([]LogEntry, 0, max),
		max:  max,
	}
}

func (lm *LogManager) Add(level, msg string) {
	entry := LogEntry{
		Time:  time.Now().Format("2006-01-02 15:04:05"),
		Level: level,
		Msg:   msg,
	}
	lm.mu.Lock()
	defer lm.mu.Unlock()
	lm.logs = append(lm.logs, entry)
	if len(lm.logs) > lm.max {
		lm.logs = lm.logs[1:]
	}
}

func (lm *LogManager) GetAll(limit int) []LogEntry {
	lm.mu.RLock()
	defer lm.mu.RUnlock()
	count := len(lm.logs)
	if limit > 0 && limit < count {
		count = limit
	}
	start := len(lm.logs) - count
	if start < 0 {
		start = 0
	}
	result := make([]LogEntry, count)
	copy(result, lm.logs[start:])
	return result
}

func (lm *LogManager) Clear() {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	lm.logs = lm.logs[:0]
}