package bloom

import (
	"fmt"
	"log"
	"os"
)

// Logger определяет интерфейс для структурированного логирования.
// Позволяет интегрировать любой логгер (zap, zerolog, slog и т.д.)
type Logger interface {
	// Info логирует информационное сообщение с дополнительными key-value парами
	Info(msg string, keysAndValues ...interface{})

	// Error логирует ошибку с дополнительными key-value парами
	Error(msg string, err error, keysAndValues ...interface{})

	// Debug логирует отладочное сообщение с дополнительными key-value парами
	Debug(msg string, keysAndValues ...interface{})
}

// NoOpLogger - реализация Logger, которая ничего не делает.
// Используется по умолчанию, когда логирование не требуется.
type NoOpLogger struct{}

// Info не выполняет никаких действий
func (l *NoOpLogger) Info(msg string, keysAndValues ...interface{}) {}

// Error не выполняет никаких действий
func (l *NoOpLogger) Error(msg string, err error, keysAndValues ...interface{}) {}

// Debug не выполняет никаких действий
func (l *NoOpLogger) Debug(msg string, keysAndValues ...interface{}) {}

// LogLevel определяет уровень логирования
type LogLevel int

const (
	// LevelDebug - отладочные сообщения
	LevelDebug LogLevel = iota
	// LevelInfo - информационные сообщения
	LevelInfo
	// LevelError - только ошибки
	LevelError
)

// StdLogger - простая реализация Logger, которая пишет в stdout.
// Подходит для примеров и простых случаев использования.
type StdLogger struct {
	level  LogLevel
	logger *log.Logger
}

// NewStdLogger создает новый StdLogger с заданным уровнем логирования
func NewStdLogger(level LogLevel) *StdLogger {
	return &StdLogger{
		level:  level,
		logger: log.New(os.Stdout, "", log.LstdFlags),
	}
}

// Info логирует информационное сообщение, если уровень <= LevelInfo
func (l *StdLogger) Info(msg string, keysAndValues ...interface{}) {
	if l.level <= LevelInfo {
		l.logger.Printf("[INFO] %s %s", msg, formatKeyValues(keysAndValues...))
	}
}

// Error логирует ошибку, если уровень <= LevelError
func (l *StdLogger) Error(msg string, err error, keysAndValues ...interface{}) {
	if l.level <= LevelError {
		kvs := append([]interface{}{"error", err}, keysAndValues...)
		l.logger.Printf("[ERROR] %s %s", msg, formatKeyValues(kvs...))
	}
}

// Debug логирует отладочное сообщение, если уровень <= LevelDebug
func (l *StdLogger) Debug(msg string, keysAndValues ...interface{}) {
	if l.level <= LevelDebug {
		l.logger.Printf("[DEBUG] %s %s", msg, formatKeyValues(keysAndValues...))
	}
}

// formatKeyValues форматирует key-value пары в строку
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
