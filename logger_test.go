package bloom

import (
	"bytes"
	"log"
	"strings"
	"testing"
)

func TestNoOpLogger(t *testing.T) {
	logger := &NoOpLogger{}

	// These should not panic
	t.Run("Info does nothing", func(t *testing.T) {
		logger.Info("test message", "key", "value")
	})

	t.Run("Error does nothing", func(t *testing.T) {
		logger.Error("test error", nil, "key", "value")
	})

	t.Run("Debug does nothing", func(t *testing.T) {
		logger.Debug("test debug", "key", "value")
	})
}

func TestStdLogger(t *testing.T) {
	t.Run("Info logs at LevelInfo", func(t *testing.T) {
		var buf bytes.Buffer
		logger := &StdLogger{
			level:  LevelInfo,
			logger: log.New(&buf, "", 0),
		}

		logger.Info("test message", "key1", "value1", "key2", 42)

		output := buf.String()
		if !strings.Contains(output, "[INFO]") {
			t.Errorf("expected [INFO] in output, got: %s", output)
		}
		if !strings.Contains(output, "test message") {
			t.Errorf("expected 'test message' in output, got: %s", output)
		}
		if !strings.Contains(output, "key1=value1") {
			t.Errorf("expected 'key1=value1' in output, got: %s", output)
		}
		if !strings.Contains(output, "key2=42") {
			t.Errorf("expected 'key2=42' in output, got: %s", output)
		}
	})

	t.Run("Info skipped at LevelError", func(t *testing.T) {
		var buf bytes.Buffer
		logger := &StdLogger{
			level:  LevelError,
			logger: log.New(&buf, "", 0),
		}

		logger.Info("test message")

		if buf.Len() != 0 {
			t.Errorf("expected no output at LevelError, got: %s", buf.String())
		}
	})

	t.Run("Error logs at LevelError", func(t *testing.T) {
		var buf bytes.Buffer
		logger := &StdLogger{
			level:  LevelError,
			logger: log.New(&buf, "", 0),
		}

		testErr := ErrEmptyData
		logger.Error("test error", testErr, "context", "value")

		output := buf.String()
		if !strings.Contains(output, "[ERROR]") {
			t.Errorf("expected [ERROR] in output, got: %s", output)
		}
		if !strings.Contains(output, "test error") {
			t.Errorf("expected 'test error' in output, got: %s", output)
		}
		if !strings.Contains(output, "error=") {
			t.Errorf("expected 'error=' in output, got: %s", output)
		}
	})

	t.Run("Debug logs at LevelDebug", func(t *testing.T) {
		var buf bytes.Buffer
		logger := &StdLogger{
			level:  LevelDebug,
			logger: log.New(&buf, "", 0),
		}

		logger.Debug("debug message", "detail", "info")

		output := buf.String()
		if !strings.Contains(output, "[DEBUG]") {
			t.Errorf("expected [DEBUG] in output, got: %s", output)
		}
		if !strings.Contains(output, "debug message") {
			t.Errorf("expected 'debug message' in output, got: %s", output)
		}
	})

	t.Run("Debug skipped at LevelInfo", func(t *testing.T) {
		var buf bytes.Buffer
		logger := &StdLogger{
			level:  LevelInfo,
			logger: log.New(&buf, "", 0),
		}

		logger.Debug("debug message")

		if buf.Len() != 0 {
			t.Errorf("expected no output at LevelInfo for Debug, got: %s", buf.String())
		}
	})

	t.Run("Debug skipped at LevelError", func(t *testing.T) {
		var buf bytes.Buffer
		logger := &StdLogger{
			level:  LevelError,
			logger: log.New(&buf, "", 0),
		}

		logger.Debug("debug message")

		if buf.Len() != 0 {
			t.Errorf("expected no output at LevelError for Debug, got: %s", buf.String())
		}
	})
}

func TestNewStdLogger(t *testing.T) {
	t.Run("creates logger with correct level", func(t *testing.T) {
		logger := NewStdLogger(LevelDebug)
		if logger == nil {
			t.Fatal("NewStdLogger returned nil")
		}
		if logger.level != LevelDebug {
			t.Errorf("level = %v, want %v", logger.level, LevelDebug)
		}
		if logger.logger == nil {
			t.Error("internal logger is nil")
		}
	})
}

func TestFormatKeyValues(t *testing.T) {
	t.Run("empty input", func(t *testing.T) {
		result := formatKeyValues()
		if result != "" {
			t.Errorf("formatKeyValues() = %q, want empty string", result)
		}
	})

	t.Run("single key-value pair", func(t *testing.T) {
		result := formatKeyValues("key", "value")
		if !strings.Contains(result, "key=value") {
			t.Errorf("formatKeyValues() = %q, want to contain 'key=value'", result)
		}
	})

	t.Run("multiple key-value pairs", func(t *testing.T) {
		result := formatKeyValues("key1", "value1", "key2", 42, "key3", true)
		if !strings.Contains(result, "key1=value1") {
			t.Errorf("formatKeyValues() = %q, want to contain 'key1=value1'", result)
		}
		if !strings.Contains(result, "key2=42") {
			t.Errorf("formatKeyValues() = %q, want to contain 'key2=42'", result)
		}
		if !strings.Contains(result, "key3=true") {
			t.Errorf("formatKeyValues() = %q, want to contain 'key3=true'", result)
		}
	})

	t.Run("odd number of arguments (missing value)", func(t *testing.T) {
		result := formatKeyValues("key1", "value1", "orphan_key")
		if !strings.Contains(result, "key1=value1") {
			t.Errorf("formatKeyValues() = %q, want to contain 'key1=value1'", result)
		}
		if !strings.Contains(result, "orphan_key=<missing>") {
			t.Errorf("formatKeyValues() = %q, want to contain 'orphan_key=<missing>'", result)
		}
	})

	t.Run("nil value", func(t *testing.T) {
		result := formatKeyValues("key", nil)
		if !strings.Contains(result, "key=<nil>") {
			t.Errorf("formatKeyValues() = %q, want to contain 'key=<nil>'", result)
		}
	})
}

func TestLogLevel_Order(t *testing.T) {
	// Verify log levels are in correct order
	if LevelDebug >= LevelInfo {
		t.Error("LevelDebug should be less than LevelInfo")
	}
	if LevelInfo >= LevelError {
		t.Error("LevelInfo should be less than LevelError")
	}
}

// Benchmark for logger overhead
func BenchmarkNoOpLogger_Info(b *testing.B) {
	logger := &NoOpLogger{}
	for i := 0; i < b.N; i++ {
		logger.Info("message", "key", "value")
	}
}

func BenchmarkStdLogger_Info(b *testing.B) {
	var buf bytes.Buffer
	logger := &StdLogger{
		level:  LevelInfo,
		logger: log.New(&buf, "", 0),
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info("message", "key", "value")
	}
}

func BenchmarkFormatKeyValues(b *testing.B) {
	for i := 0; i < b.N; i++ {
		formatKeyValues("key1", "value1", "key2", 42, "key3", true)
	}
}
