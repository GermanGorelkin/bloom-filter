package bloom

import (
	"fmt"
	"log"
	"os"
)

// Logger defines the interface for structured logging.
// Allows integrating any logger (zap, zerolog, slog, etc.)
type Logger interface {
	// Info logs an informational message with additional key-value pairs
	Info(msg string, keysAndValues ...interface{})

	// Error logs an error with additional key-value pairs
	Error(msg string, err error, keysAndValues ...interface{})

	// Debug logs a debug message with additional key-value pairs
	Debug(msg string, keysAndValues ...interface{})
}

// NoOpLogger is a Logger implementation that does nothing.
// Used by default when logging is not required.
type NoOpLogger struct{}

// Info does nothing
func (l *NoOpLogger) Info(msg string, keysAndValues ...interface{}) {}

// Error does nothing
func (l *NoOpLogger) Error(msg string, err error, keysAndValues ...interface{}) {}

// Debug does nothing
func (l *NoOpLogger) Debug(msg string, keysAndValues ...interface{}) {}

// LogLevel defines the logging level
type LogLevel int

const (
	// LevelDebug - debug messages
	LevelDebug LogLevel = iota
	// LevelInfo - informational messages
	LevelInfo
	// LevelError - errors only
	LevelError
)

// StdLogger is a simple Logger implementation that writes to stdout.
// Suitable for examples and simple use cases.
type StdLogger struct {
	level  LogLevel
	logger *log.Logger
}

// NewStdLogger creates a new StdLogger with the specified logging level
func NewStdLogger(level LogLevel) *StdLogger {
	return &StdLogger{
		level:  level,
		logger: log.New(os.Stdout, "", log.LstdFlags),
	}
}

// Info logs an informational message if level <= LevelInfo
func (l *StdLogger) Info(msg string, keysAndValues ...interface{}) {
	if l.level <= LevelInfo {
		l.logger.Printf("[INFO] %s %s", msg, formatKeyValues(keysAndValues...))
	}
}

// Error logs an error if level <= LevelError
func (l *StdLogger) Error(msg string, err error, keysAndValues ...interface{}) {
	if l.level <= LevelError {
		kvs := append([]interface{}{"error", err}, keysAndValues...)
		l.logger.Printf("[ERROR] %s %s", msg, formatKeyValues(kvs...))
	}
}

// Debug logs a debug message if level <= LevelDebug
func (l *StdLogger) Debug(msg string, keysAndValues ...interface{}) {
	if l.level <= LevelDebug {
		l.logger.Printf("[DEBUG] %s %s", msg, formatKeyValues(keysAndValues...))
	}
}

// formatKeyValues formats key-value pairs into a string
func formatKeyValues(keysAndValues ...interface{}) string {
	if len(keysAndValues) == 0 {
		return ""
	}

	result := ""
	for i := 0; i < len(keysAndValues); i += 2 {
		if i+1 < len(keysAndValues) {
			result += fmt.Sprintf("%v=%v ", keysAndValues[i], keysAndValues[i+1])
		} else {
			result += fmt.Sprintf("%v=<missing> ", keysAndValues[i])
		}
	}
	return result
}
