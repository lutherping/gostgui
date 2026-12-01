package utils

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// LogEntry represents a structured log record pushed to the frontend and stored in history.
type LogEntry struct {
	ID        int64  `json:"id"`
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"`  // INFO, WARN, ERROR, DEBUG
	Source    string `json:"source"` // manager, gost
	Message   string `json:"message"`
}

const maxLogEntries = 2500

var (
	pemBlockRegex = regexp.MustCompile(`(?s)-----BEGIN [^-]+-----.*?-----END [^-]+-----`)
	kvSecretRegex = regexp.MustCompile(`(?i)(password|passphrase|private_?key|credential)\s*[:=]\s*["']?([^\s"',}]+)["']?`)
)

// Logger manages structured logs, sensitive-value scrubbing, file persistence, and event broadcasting.
type Logger struct {
	mu          sync.RWMutex
	entries     []LogEntry
	nextID      int64
	minLevel    int
	logFile     *os.File
	secrets     map[string]struct{}
	emitHandler func(eventName string, data any)
}

var (
	defaultLogger *Logger
	loggerOnce    sync.Once
)

// GetLogger returns the singleton application logger.
func GetLogger() *Logger {
	loggerOnce.Do(func() {
		defaultLogger = &Logger{
			entries:  make([]LogEntry, 0, 512),
			nextID:   1,
			minLevel: levelRank("INFO"),
			secrets:  make(map[string]struct{}),
		}
		if paths, err := GetAppPaths(); err == nil {
			logPath := filepath.Join(paths.LogsDir, fmt.Sprintf("gost-manager-%s.log", time.Now().Format("2006-01-02")))
			if f, ferr := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600); ferr == nil {
				defaultLogger.logFile = f
			}
		}
	})
	return defaultLogger
}

func levelRank(level string) int {
	switch strings.ToUpper(strings.TrimSpace(level)) {
	case "DEBUG":
		return 10
	case "INFO":
		return 20
	case "WARN", "WARNING":
		return 30
	case "ERROR", "FATAL":
		return 40
	default:
		return 20
	}
}

// NormalizeLevel maps raw level strings to DEBUG / INFO / WARN / ERROR.
func NormalizeLevel(level string) string {
	switch strings.ToUpper(strings.TrimSpace(level)) {
	case "DEBUG", "TRACE":
		return "DEBUG"
	case "WARN", "WARNING":
		return "WARN"
	case "ERROR", "FATAL", "PANIC":
		return "ERROR"
	default:
		return "INFO"
	}
}

// SetEmitter attaches Wails runtime EventsEmit callback.
func (l *Logger) SetEmitter(fn func(eventName string, data any)) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.emitHandler = fn
}

// SetLevel updates the minimum log level.
func (l *Logger) SetLevel(level string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.minLevel = levelRank(level)
}

// RegisterSecret registers a sensitive value so it will always be redacted from any log line.
func (l *Logger) RegisterSecret(secret string) {
	secret = strings.TrimSpace(secret)
	if len(secret) < 2 {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.secrets[secret] = struct{}{}
}

// Sanitize scrubs registered secrets, PEM private keys, and password/passphrase key-value pairs.
func (l *Logger) Sanitize(raw string) string {
	if raw == "" {
		return ""
	}
	out := pemBlockRegex.ReplaceAllString(raw, "[REDACTED_PRIVATE_KEY]")
	out = kvSecretRegex.ReplaceAllString(out, "$1=[REDACTED]")

	l.mu.RLock()
	for s := range l.secrets {
		if s != "" && strings.Contains(out, s) {
			out = strings.ReplaceAll(out, s, "[REDACTED]")
		}
	}
	l.mu.RUnlock()
	return out
}

// Log records a log message from the given source and broadcasts `gost:log`.
func (l *Logger) Log(level, source, msg string) {
	normLevel := NormalizeLevel(level)
	cleanMsg := strings.TrimSpace(l.Sanitize(msg))
	if cleanMsg == "" {
		return
	}

	l.mu.Lock()
	if levelRank(normLevel) < l.minLevel && normLevel == "DEBUG" {
		l.mu.Unlock()
		return
	}

	entry := LogEntry{
		ID:        l.nextID,
		Timestamp: time.Now().Format("2006-01-02 15:04:05.000"),
		Level:     normLevel,
		Source:    source,
		Message:   cleanMsg,
	}
	l.nextID++
	l.entries = append(l.entries, entry)
	if len(l.entries) > maxLogEntries {
		l.entries = append([]LogEntry(nil), l.entries[len(l.entries)-maxLogEntries:]...)
	}

	if l.logFile != nil {
		line := fmt.Sprintf("[%s] [%s] [%s] %s\n", entry.Timestamp, entry.Level, entry.Source, entry.Message)
		_, _ = l.logFile.WriteString(line)
	}
	emitter := l.emitHandler
	l.mu.Unlock()

	if emitter != nil {
		emitter("gost:log", entry)
	}
}

func (l *Logger) Info(msg string)  { l.Log("INFO", "manager", msg) }
func (l *Logger) Warn(msg string)  { l.Log("WARN", "manager", msg) }
func (l *Logger) Error(msg string) { l.Log("ERROR", "manager", msg) }
func (l *Logger) Debug(msg string) { l.Log("DEBUG", "manager", msg) }

func (l *Logger) Infof(format string, args ...any)  { l.Info(fmt.Sprintf(format, args...)) }
func (l *Logger) Warnf(format string, args ...any)  { l.Warn(fmt.Sprintf(format, args...)) }
func (l *Logger) Errorf(format string, args ...any) { l.Error(fmt.Sprintf(format, args...)) }
func (l *Logger) Debugf(format string, args ...any) { l.Debug(fmt.Sprintf(format, args...)) }

// LogGostLine parses a stdout/stderr line from GOST v3 (JSON or text) and records it safely.
func (l *Logger) LogGostLine(line string) {
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}

	level := "INFO"
	msg := line

	// GOST v3 default JSON or structured log parsing
	if strings.HasPrefix(line, "{") && strings.HasSuffix(line, "}") {
		var payload map[string]any
		if err := json.Unmarshal([]byte(line), &payload); err == nil {
			if lv, ok := payload["level"].(string); ok {
				level = NormalizeLevel(lv)
			}
			var parts []string
			if kind, ok := payload["kind"].(string); ok && kind != "" {
				parts = append(parts, fmt.Sprintf("[%s]", kind))
			}
			if svc, ok := payload["service"].(string); ok && svc != "" {
				parts = append(parts, fmt.Sprintf("(%s)", svc))
			}
			if m, ok := payload["msg"].(string); ok && m != "" {
				parts = append(parts, m)
			} else {
				parts = append(parts, line)
			}
			msg = strings.Join(parts, " ")
		}
	} else {
		lower := strings.ToLower(line)
		switch {
		case strings.Contains(lower, "level=error") || strings.Contains(lower, " error ") || strings.Contains(lower, "fatal"):
			level = "ERROR"
		case strings.Contains(lower, "level=warn") || strings.Contains(lower, " warn"):
			level = "WARN"
		case strings.Contains(lower, "level=debug") || strings.Contains(lower, "level=trace"):
			level = "DEBUG"
		}
	}

	l.Log(level, "gost", msg)
}

// GetEntries returns filtered buffered log entries.
func (l *Logger) GetEntries(levelFilter string, keyword string, limit int) []LogEntry {
	l.mu.RLock()
	defer l.mu.RUnlock()

	levelFilter = strings.ToUpper(strings.TrimSpace(levelFilter))
	keyword = strings.ToLower(strings.TrimSpace(keyword))

	var result []LogEntry
	for _, e := range l.entries {
		if levelFilter != "" && levelFilter != "ALL" && e.Level != levelFilter {
			continue
		}
		if keyword != "" && !strings.Contains(strings.ToLower(e.Message), keyword) && !strings.Contains(strings.ToLower(e.Source), keyword) {
			continue
		}
		result = append(result, e)
	}
	if limit > 0 && len(result) > limit {
		result = result[len(result)-limit:]
	}
	return result
}

// Clear clears the in-memory log display buffer.
func (l *Logger) Clear() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = make([]LogEntry, 0, 256)
}

// ExportToFile exports filtered logs to a target file path.
func (l *Logger) ExportToFile(filePath, levelFilter, keyword string) error {
	entries := l.GetEntries(levelFilter, keyword, 0)
	var sb strings.Builder
	for _, e := range entries {
		sb.WriteString(fmt.Sprintf("[%s] [%s] [%s] %s\n", e.Timestamp, e.Level, e.Source, e.Message))
	}
	return os.WriteFile(filePath, []byte(sb.String()), 0600)
}

// Close closes the underlying log file.
func (l *Logger) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.logFile != nil {
		_ = l.logFile.Close()
		l.logFile = nil
	}
}
