package logger

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name          string
		level         string
		expectError   bool
		expectedLevel slog.Level
	}{
		{"debug level", "debug", false, slog.LevelDebug},
		{"info level", "info", false, slog.LevelInfo},
		{"warn level", "warn", false, slog.LevelWarn},
		{"error level", "error", false, slog.LevelError},
		{"invalid level", "invalid", true, slog.LevelInfo},
		{"empty level", "", true, slog.LevelInfo},
		{"case sensitive", "DEBUG", true, slog.LevelInfo},
		{"numeric level", "0", true, slog.LevelInfo},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger, err := New(tt.level)

			if tt.expectError {
				if err == nil {
					t.Errorf("New(%q) expected error, got nil", tt.level)
				}
				if logger != nil {
					t.Errorf("New(%q) expected nil logger on error, got %v", tt.level, logger)
				}
				return
			}

			if err != nil {
				t.Errorf("New(%q) unexpected error: %v", tt.level, err)
				return
			}

			if logger == nil {
				t.Errorf("New(%q) returned nil logger", tt.level)
				return
			}

			// Test that the logger was set as default
			defaultLogger := slog.Default()
			if defaultLogger != logger {
				t.Errorf("New(%q) did not set logger as default", tt.level)
			}
		})
	}
}

func TestParseLogLevel(t *testing.T) {
	tests := []struct {
		name          string
		level         string
		expectedLevel slog.Level
		expectError   bool
	}{
		{"debug", "debug", slog.LevelDebug, false},
		{"info", "info", slog.LevelInfo, false},
		{"warn", "warn", slog.LevelWarn, false},
		{"error", "error", slog.LevelError, false},
		{"invalid", "invalid", slog.LevelInfo, true},
		{"empty", "", slog.LevelInfo, true},
		{"uppercase", "INFO", slog.LevelInfo, true},
		{"mixed case", "Debug", slog.LevelInfo, true},
		{"space", " info ", slog.LevelInfo, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			level, err := parseLogLevel(tt.level)

			if tt.expectError {
				if err == nil {
					t.Errorf("parseLogLevel(%q) expected error, got nil", tt.level)
				}
				// Check error message contains expected information
				if err != nil && !strings.Contains(err.Error(), "invalid log level") {
					t.Errorf("parseLogLevel(%q) error message should contain 'invalid log level', got: %v", tt.level, err)
				}
				return
			}

			if err != nil {
				t.Errorf("parseLogLevel(%q) unexpected error: %v", tt.level, err)
				return
			}

			if level != tt.expectedLevel {
				t.Errorf("parseLogLevel(%q) = %v, want %v", tt.level, level, tt.expectedLevel)
			}
		})
	}
}

func TestSetLevel(t *testing.T) {
	// Create initial logger
	initialLogger, err := New("info")
	if err != nil {
		t.Fatalf("Failed to create initial logger: %v", err)
	}

	tests := []struct {
		name        string
		level       string
		expectError bool
	}{
		{"change to debug", "debug", false},
		{"change to warn", "warn", false},
		{"change to error", "error", false},
		{"change to info", "info", false},
		{"invalid level", "invalid", true},
		{"empty level", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newLogger, err := SetLevel(initialLogger, tt.level)

			if tt.expectError {
				if err == nil {
					t.Errorf("SetLevel(%q) expected error, got nil", tt.level)
				}
				if newLogger != nil {
					t.Errorf("SetLevel(%q) expected nil logger on error, got %v", tt.level, newLogger)
				}
				return
			}

			if err != nil {
				t.Errorf("SetLevel(%q) unexpected error: %v", tt.level, err)
				return
			}

			if newLogger == nil {
				t.Errorf("SetLevel(%q) returned nil logger", tt.level)
				return
			}

			// Test that the new logger was set as default
			defaultLogger := slog.Default()
			if defaultLogger != newLogger {
				t.Errorf("SetLevel(%q) did not set new logger as default", tt.level)
			}
		})
	}
}

func TestLoggerOutput(t *testing.T) {
	// Capture stdout to test log output
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	defer func() {
		os.Stdout = oldStdout
		w.Close()
	}()

	// Create logger with debug level
	logger, err := New("debug")
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	// Log a test message
	testMessage := "test log message"
	logger.Info(testMessage, slog.String("key", "value"))

	// Close writer and read output
	w.Close()
	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()

	// Verify the output contains our message
	if !strings.Contains(output, testMessage) {
		t.Errorf("Log output does not contain expected message %q, got: %s", testMessage, output)
	}

	// Verify structured logging format (should contain key=value)
	if !strings.Contains(output, "key=value") {
		t.Errorf("Log output does not contain structured data, got: %s", output)
	}
}

func TestLoggerLevels(t *testing.T) {
	tests := []struct {
		name         string
		loggerLevel  string
		logLevel     slog.Level
		shouldAppear bool
	}{
		{"debug logger with debug log", "debug", slog.LevelDebug, true},
		{"debug logger with info log", "debug", slog.LevelInfo, true},
		{"debug logger with warn log", "debug", slog.LevelWarn, true},
		{"debug logger with error log", "debug", slog.LevelError, true},
		{"info logger with debug log", "info", slog.LevelDebug, false},
		{"info logger with info log", "info", slog.LevelInfo, true},
		{"info logger with warn log", "info", slog.LevelWarn, true},
		{"info logger with error log", "info", slog.LevelError, true},
		{"warn logger with debug log", "warn", slog.LevelDebug, false},
		{"warn logger with info log", "warn", slog.LevelInfo, false},
		{"warn logger with warn log", "warn", slog.LevelWarn, true},
		{"warn logger with error log", "warn", slog.LevelError, true},
		{"error logger with debug log", "error", slog.LevelDebug, false},
		{"error logger with info log", "error", slog.LevelInfo, false},
		{"error logger with warn log", "error", slog.LevelWarn, false},
		{"error logger with error log", "error", slog.LevelError, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Capture stdout
			oldStdout := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			// Create logger
			logger, err := New(tt.loggerLevel)
			if err != nil {
				t.Fatalf("Failed to create logger: %v", err)
			}

			// Log message at specified level
			testMessage := "level test message"
			logger.Log(context.Background(), tt.logLevel, testMessage)

			// Close writer and read output
			w.Close()
			var buf bytes.Buffer
			io.Copy(&buf, r)
			output := buf.String()

			// Restore stdout
			os.Stdout = oldStdout

			// Check if message appears in output
			messageAppears := strings.Contains(output, testMessage)
			if messageAppears != tt.shouldAppear {
				t.Errorf("Message appearance = %v, want %v. Output: %s",
					messageAppears, tt.shouldAppear, output)
			}
		})
	}
}

func TestLoggerErrorMessages(t *testing.T) {
	tests := []string{
		"invalid",
		"",
		"DEBUG",
		"Info",
		"warning",
		"err",
		"123",
	}

	for _, level := range tests {
		t.Run("invalid_level_"+level, func(t *testing.T) {
			_, err := New(level)
			if err == nil {
				t.Errorf("New(%q) should return error for invalid level", level)
				return
			}

			errorMsg := err.Error()
			expectedParts := []string{
				"invalid log level",
				level,
				"debug, info, warn, error",
			}

			for _, part := range expectedParts {
				if !strings.Contains(errorMsg, part) {
					t.Errorf("Error message should contain %q, got: %s", part, errorMsg)
				}
			}
		})
	}
}

// Test that multiple calls to New() work correctly
func TestMultipleNewCalls(t *testing.T) {
	logger1, err := New("debug")
	if err != nil {
		t.Fatalf("First New() call failed: %v", err)
	}

	logger2, err := New("error")
	if err != nil {
		t.Fatalf("Second New() call failed: %v", err)
	}

	// The second logger should now be the default
	if slog.Default() != logger2 {
		t.Error("Second logger should be set as default")
	}

	// First logger should still be valid but not default
	if logger1 == nil {
		t.Error("First logger should still be valid")
	}
}

// Benchmark the logger creation
func BenchmarkNew(b *testing.B) {
	levels := []string{"debug", "info", "warn", "error"}

	for i := 0; i < b.N; i++ {
		level := levels[i%len(levels)]
		logger, err := New(level)
		if err != nil {
			b.Fatalf("New(%q) failed: %v", level, err)
		}
		if logger == nil {
			b.Fatalf("New(%q) returned nil logger", level)
		}
	}
}

// Benchmark log level parsing
func BenchmarkParseLogLevel(b *testing.B) {
	levels := []string{"debug", "info", "warn", "error"}

	for i := 0; i < b.N; i++ {
		level := levels[i%len(levels)]
		_, err := parseLogLevel(level)
		if err != nil {
			b.Fatalf("parseLogLevel(%q) failed: %v", level, err)
		}
	}
}
