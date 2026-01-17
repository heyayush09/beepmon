package logger

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

var (
	levelNames = map[Level]string{
		LevelDebug: "DEBUG",
		LevelInfo:  "INFO",
		LevelWarn:  "WARN",
		LevelError: "ERROR",
	}
	levelColors = map[Level]string{
		LevelDebug: "\033[34m", // Blue
		LevelInfo:  "\033[32m", // Green
		LevelWarn:  "\033[33m", // Yellow
		LevelError: "\033[31m", // Red
	}
	resetColor = "\033[0m"
)

type Logger struct {
	mu       sync.Mutex
	out      io.Writer
	minLevel Level
}

var instance *Logger
var once sync.Once

func Init(levelStr string) {
	once.Do(func() {
		lvl := parseLevel(levelStr)
		instance = &Logger{
			out:      os.Stdout,
			minLevel: lvl,
		}
	})
}

func Get() *Logger {
	if instance == nil {
		Init("info")
	}
	return instance
}

func parseLevel(s string) Level {
	switch strings.ToUpper(s) {
	case "DEBUG":
		return LevelDebug
	case "WARN":
		return LevelWarn
	case "ERROR":
		return LevelError
	default:
		return LevelInfo
	}
}

func (l *Logger) Info(msg string, args ...any) {
	l.log(LevelInfo, msg, args...)
}

func (l *Logger) Warn(msg string, args ...any) {
	l.log(LevelWarn, msg, args...)
}

func (l *Logger) Error(msg string, args ...any) {
	l.log(LevelError, msg, args...)
}

func (l *Logger) Debug(msg string, args ...any) {
	l.log(LevelDebug, msg, args...)
}

func (l *Logger) ErrorWithPayload(msg string, payload []byte, args ...any) {
	baseMsg := fmt.Sprintf(msg, args...)

	fullMsg := fmt.Sprintf("%s\nPayload:\n%s", baseMsg, string(payload))

	l.log(LevelError, "%s", fullMsg)
}

func (l *Logger) log(level Level, msg string, args ...any) {
	if level < l.minLevel {
		return
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	timestamp := time.Now().UTC().Format(time.RFC3339)
	color := levelColors[level]
	label := levelNames[level]

	formattedMsg := fmt.Sprintf(msg, args...)
	fmt.Fprintf(l.out, "%s %s[%s]%s %s\n", timestamp, color, label, resetColor, formattedMsg)
}

func Info(msg string, args ...any)  { Get().Info(msg, args...) }
func Warn(msg string, args ...any)  { Get().Warn(msg, args...) }
func Error(msg string, args ...any) { Get().Error(msg, args...) }
func Debug(msg string, args ...any) { Get().Debug(msg, args...) }

func ErrorWithPayload(msg string, payload []byte, args ...any) {
	Get().ErrorWithPayload(msg, payload, args...)
}
