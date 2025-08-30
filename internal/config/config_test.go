package config

import (
	"flag"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestLoadFromYAML(t *testing.T) {
	// Create a temporary YAML file for testing
	tempFile, err := os.CreateTemp("", "test_config_*.yaml")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tempFile.Name())

	// Valid YAML configuration
	validYAML := `
tcp:
  remote_ip: "192.168.1.100"
  remote_port: 502
  unit_id: 1
  registers: [100, 101, 102]
  poll_interval: "5s"

rtu:
  port: "/dev/ttyUSB0"
  baudrate: 9600
  parity: "N"
  stop_bits: 1
  unit_id: 1

server:
  targets: [0, 1, 2]
  store_size: 1000
  log_level: "info"
`

	// Write valid YAML to temp file
	if _, err := tempFile.WriteString(validYAML); err != nil {
		t.Fatalf("Failed to write temp file: %v", err)
	}
	if err := tempFile.Close(); err != nil {
		t.Fatalf("Failed to close temp file: %v", err)
	}

	// Test loading valid YAML
	t.Run("valid YAML", func(t *testing.T) {
		cfg, err := LoadFromYAML(tempFile.Name())
		if err != nil {
			t.Fatalf("LoadFromYAML() failed: %v", err)
		}

		// Verify configuration values
		if cfg.TCP.RemoteIP != "192.168.1.100" {
			t.Errorf("TCP.RemoteIP = %q, want %q", cfg.TCP.RemoteIP, "192.168.1.100")
		}
		if cfg.TCP.RemotePort != 502 {
			t.Errorf("TCP.RemotePort = %d, want %d", cfg.TCP.RemotePort, 502)
		}
		if cfg.TCP.UnitID != 1 {
			t.Errorf("TCP.UnitID = %d, want %d", cfg.TCP.UnitID, 1)
		}
		if !reflect.DeepEqual(cfg.TCP.Registers, []int{100, 101, 102}) {
			t.Errorf("TCP.Registers = %v, want %v", cfg.TCP.Registers, []int{100, 101, 102})
		}
		if cfg.TCP.PollInterval != "5s" {
			t.Errorf("TCP.PollInterval = %q, want %q", cfg.TCP.PollInterval, "5s")
		}

		if cfg.RTU.Port != "/dev/ttyUSB0" {
			t.Errorf("RTU.Port = %q, want %q", cfg.RTU.Port, "/dev/ttyUSB0")
		}
		if cfg.RTU.Baudrate != 9600 {
			t.Errorf("RTU.Baudrate = %d, want %d", cfg.RTU.Baudrate, 9600)
		}
		if cfg.RTU.Parity != "N" {
			t.Errorf("RTU.Parity = %q, want %q", cfg.RTU.Parity, "N")
		}
		if cfg.RTU.StopBits != 1 {
			t.Errorf("RTU.StopBits = %d, want %d", cfg.RTU.StopBits, 1)
		}
		if cfg.RTU.UnitID != 1 {
			t.Errorf("RTU.UnitID = %d, want %d", cfg.RTU.UnitID, 1)
		}

		if !reflect.DeepEqual(cfg.Server.Targets, []int{0, 1, 2}) {
			t.Errorf("Server.Targets = %v, want %v", cfg.Server.Targets, []int{0, 1, 2})
		}
		if cfg.Server.StoreSize != 1000 {
			t.Errorf("Server.StoreSize = %d, want %d", cfg.Server.StoreSize, 1000)
		}
		if cfg.Server.LogLevel != "info" {
			t.Errorf("Server.LogLevel = %q, want %q", cfg.Server.LogLevel, "info")
		}
	})

	// Test file not found
	t.Run("file not found", func(t *testing.T) {
		_, err := LoadFromYAML("nonexistent_file.yaml")
		if err == nil {
			t.Error("LoadFromYAML() should fail for nonexistent file")
		}
		if !strings.Contains(err.Error(), "failed to open config file") {
			t.Errorf("Error should mention file opening, got: %v", err)
		}
	})

	// Test invalid YAML
	t.Run("invalid YAML", func(t *testing.T) {
		invalidFile, err := os.CreateTemp("", "invalid_*.yaml")
		if err != nil {
			t.Fatalf("Failed to create temp file: %v", err)
		}
		defer os.Remove(invalidFile.Name())

		invalidYAML := `
tcp:
  remote_ip: "192.168.1.100"
  invalid_yaml: [unclosed
`
		invalidFile.WriteString(invalidYAML)
		invalidFile.Close()

		_, err = LoadFromYAML(invalidFile.Name())
		if err == nil {
			t.Error("LoadFromYAML() should fail for invalid YAML")
		}
		if !strings.Contains(err.Error(), "failed to decode YAML") {
			t.Errorf("Error should mention YAML decoding, got: %v", err)
		}
	})
}

func TestParseCSVInts(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expected    []int
		expectError bool
	}{
		{"valid simple list", "1,2,3", []int{1, 2, 3}, false},
		{"valid with spaces", " 1 , 2 , 3 ", []int{1, 2, 3}, false},
		{"single value", "100", []int{100}, false},
		{"large valid values", "0,65535", []int{0, 65535}, false},
		{"mixed spacing", "1,  2,3,  4", []int{1, 2, 3, 4}, false},
		{"empty string", "", nil, true},
		{"only spaces", "   ", nil, true},
		{"invalid integer", "1,abc,3", nil, true},
		{"negative number", "1,-2,3", nil, true},
		{"too large number", "1,65536,3", nil, true},
		{"empty element", "1,,3", nil, true},
		{"leading comma", ",1,2,3", nil, true},
		{"trailing comma", "1,2,3,", nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseCSVInts(tt.input)

			if tt.expectError {
				if err == nil {
					t.Errorf("parseCSVInts(%q) expected error, got nil", tt.input)
				}
				return
			}

			if err != nil {
				t.Errorf("parseCSVInts(%q) unexpected error: %v", tt.input, err)
				return
			}

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("parseCSVInts(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestParseBasicValidation(t *testing.T) {
	// Save original os.Args and flags for cleanup
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	// Helper function to reset flags
	resetFlags := func() {
		flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
	}

	tests := []struct {
		name        string
		args        []string
		expectError bool
		errorText   string
	}{
		{
			name:        "missing tcp ip",
			args:        []string{"modlink", "-tcp-registers=100,101", "-targets=0,1", "-rtu-port=/dev/ttyUSB0"},
			expectError: true,
			errorText:   "TCP IP address is required",
		},
		{
			name:        "missing tcp registers",
			args:        []string{"modlink", "-tcp-ip=192.168.1.100", "-targets=0,1", "-rtu-port=/dev/ttyUSB0"},
			expectError: true,
			errorText:   "TCP registers list is required",
		},
		{
			name:        "missing targets",
			args:        []string{"modlink", "-tcp-ip=192.168.1.100", "-tcp-registers=100,101", "-rtu-port=/dev/ttyUSB0"},
			expectError: true,
			errorText:   "target registers list is required",
		},
		{
			name:        "missing rtu port",
			args:        []string{"modlink", "-tcp-ip=192.168.1.100", "-tcp-registers=100,101", "-targets=0,1"},
			expectError: true,
			errorText:   "RTU serial port is required",
		},
		{
			name:        "mismatched tcp registers and targets",
			args:        []string{"modlink", "-tcp-ip=192.168.1.100", "-tcp-registers=100,101,102", "-targets=0,1", "-rtu-port=/dev/ttyUSB0"},
			expectError: true,
			errorText:   "number of TCP registers",
		},
		{
			name:        "invalid tcp unit id low",
			args:        []string{"modlink", "-tcp-ip=192.168.1.100", "-tcp-registers=100,101", "-targets=0,1", "-rtu-port=/dev/ttyUSB0", "-tcp-unit=0"},
			expectError: true,
			errorText:   "invalid TCP unit ID",
		},
		{
			name:        "invalid tcp unit id high",
			args:        []string{"modlink", "-tcp-ip=192.168.1.100", "-tcp-registers=100,101", "-targets=0,1", "-rtu-port=/dev/ttyUSB0", "-tcp-unit=248"},
			expectError: true,
			errorText:   "invalid TCP unit ID",
		},
		{
			name:        "invalid rtu unit id",
			args:        []string{"modlink", "-tcp-ip=192.168.1.100", "-tcp-registers=100,101", "-targets=0,1", "-rtu-port=/dev/ttyUSB0", "-rtu-unit=248"},
			expectError: true,
			errorText:   "invalid RTU unit ID",
		},
		{
			name:        "invalid parity",
			args:        []string{"modlink", "-tcp-ip=192.168.1.100", "-tcp-registers=100,101", "-targets=0,1", "-rtu-port=/dev/ttyUSB0", "-rtu-parity=X"},
			expectError: true,
			errorText:   "invalid parity",
		},
		{
			name:        "invalid stop bits",
			args:        []string{"modlink", "-tcp-ip=192.168.1.100", "-tcp-registers=100,101", "-targets=0,1", "-rtu-port=/dev/ttyUSB0", "-rtu-stopbits=3"},
			expectError: true,
			errorText:   "invalid stop bits",
		},
		{
			name:        "invalid log level",
			args:        []string{"modlink", "-tcp-ip=192.168.1.100", "-tcp-registers=100,101", "-targets=0,1", "-rtu-port=/dev/ttyUSB0", "-log-level=verbose"},
			expectError: true,
			errorText:   "invalid log level",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetFlags()
			os.Args = tt.args

			_, err := Parse()

			if tt.expectError {
				if err == nil {
					t.Errorf("Parse() expected error, got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorText) {
					t.Errorf("Parse() error should contain %q, got: %v", tt.errorText, err)
				}
			} else {
				if err != nil {
					t.Errorf("Parse() unexpected error: %v", err)
				}
			}
		})
	}
}

func TestParseValidConfiguration(t *testing.T) {
	// Save original os.Args and flags for cleanup
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	// Reset flags
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	// Set valid command line arguments
	os.Args = []string{
		"modlink",
		"-tcp-ip=192.168.1.100",
		"-tcp-port=502",
		"-tcp-unit=5",
		"-tcp-registers=100,101,102",
		"-poll-interval=10s",
		"-rtu-port=/dev/ttyUSB0",
		"-rtu-baudrate=19200",
		"-rtu-parity=E",
		"-rtu-stopbits=2",
		"-rtu-unit=10",
		"-targets=0,1,2",
		"-store-size=2000",
		"-log-level=debug",
	}

	cfg, err := Parse()
	if err != nil {
		t.Fatalf("Parse() failed: %v", err)
	}

	// Verify all configuration values
	if cfg.TCP.RemoteIP != "192.168.1.100" {
		t.Errorf("TCP.RemoteIP = %q, want %q", cfg.TCP.RemoteIP, "192.168.1.100")
	}
	if cfg.TCP.RemotePort != 502 {
		t.Errorf("TCP.RemotePort = %d, want %d", cfg.TCP.RemotePort, 502)
	}
	if cfg.TCP.UnitID != 5 {
		t.Errorf("TCP.UnitID = %d, want %d", cfg.TCP.UnitID, 5)
	}
	if !reflect.DeepEqual(cfg.TCP.Registers, []int{100, 101, 102}) {
		t.Errorf("TCP.Registers = %v, want %v", cfg.TCP.Registers, []int{100, 101, 102})
	}
	if cfg.TCP.PollInterval != "10s" {
		t.Errorf("TCP.PollInterval = %q, want %q", cfg.TCP.PollInterval, "10s")
	}

	if cfg.RTU.Port != "/dev/ttyUSB0" {
		t.Errorf("RTU.Port = %q, want %q", cfg.RTU.Port, "/dev/ttyUSB0")
	}
	if cfg.RTU.Baudrate != 19200 {
		t.Errorf("RTU.Baudrate = %d, want %d", cfg.RTU.Baudrate, 19200)
	}
	if cfg.RTU.Parity != "E" {
		t.Errorf("RTU.Parity = %q, want %q", cfg.RTU.Parity, "E")
	}
	if cfg.RTU.StopBits != 2 {
		t.Errorf("RTU.StopBits = %d, want %d", cfg.RTU.StopBits, 2)
	}
	if cfg.RTU.UnitID != 10 {
		t.Errorf("RTU.UnitID = %d, want %d", cfg.RTU.UnitID, 10)
	}

	if !reflect.DeepEqual(cfg.Server.Targets, []int{0, 1, 2}) {
		t.Errorf("Server.Targets = %v, want %v", cfg.Server.Targets, []int{0, 1, 2})
	}
	if cfg.Server.StoreSize != 2000 {
		t.Errorf("Server.StoreSize = %d, want %d", cfg.Server.StoreSize, 2000)
	}
	if cfg.Server.LogLevel != "debug" {
		t.Errorf("Server.LogLevel = %q, want %q", cfg.Server.LogLevel, "debug")
	}
}

func TestParseNormalization(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		checkFunc func(*Config) error
	}{
		{
			name: "parity normalization lowercase",
			args: []string{"modlink", "-tcp-ip=192.168.1.100", "-tcp-registers=100", "-targets=0", "-rtu-port=/dev/ttyUSB0", "-rtu-parity=e"},
			checkFunc: func(cfg *Config) error {
				if cfg.RTU.Parity != "E" {
					return fmt.Errorf("expected normalized parity 'E', got %q", cfg.RTU.Parity)
				}
				return nil
			},
		},
		{
			name: "parity normalization with spaces",
			args: []string{"modlink", "-tcp-ip=192.168.1.100", "-tcp-registers=100", "-targets=0", "-rtu-port=/dev/ttyUSB0", "-rtu-parity= o "},
			checkFunc: func(cfg *Config) error {
				if cfg.RTU.Parity != "O" {
					return fmt.Errorf("expected normalized parity 'O', got %q", cfg.RTU.Parity)
				}
				return nil
			},
		},
		{
			name: "log level normalization",
			args: []string{"modlink", "-tcp-ip=192.168.1.100", "-tcp-registers=100", "-targets=0", "-rtu-port=/dev/ttyUSB0", "-log-level=INFO"},
			checkFunc: func(cfg *Config) error {
				if cfg.Server.LogLevel != "info" {
					return fmt.Errorf("expected normalized log level 'info', got %q", cfg.Server.LogLevel)
				}
				return nil
			},
		},
	}

	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset flags
			flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
			os.Args = tt.args

			cfg, err := Parse()
			if err != nil {
				t.Fatalf("Parse() failed: %v", err)
			}

			if err := tt.checkFunc(cfg); err != nil {
				t.Error(err)
			}
		})
	}
}

// Test YAML and CLI override combination
func TestParseYAMLWithCLIOverride(t *testing.T) {
	// Create a temporary YAML file
	tempFile, err := os.CreateTemp("", "test_config_*.yaml")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tempFile.Name())

	yaml := `
tcp:
  remote_ip: "192.168.1.100"
  remote_port: 502
  unit_id: 1
  registers: [100, 101]
  poll_interval: "5s"

rtu:
  port: "/dev/ttyUSB0"
  baudrate: 9600
  parity: "N"
  stop_bits: 1
  unit_id: 1

server:
  targets: [0, 1]
  store_size: 1000
  log_level: "info"
`

	tempFile.WriteString(yaml)
	tempFile.Close()

	// Save original os.Args and flags for cleanup
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	// Reset flags
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	// Set args with config file and some overrides
	os.Args = []string{
		"modlink",
		"-config=" + tempFile.Name(),
		"-tcp-ip=10.0.0.50",    // Override IP
		"-rtu-baudrate=115200", // Override baudrate
		"-log-level=debug",     // Override log level
	}

	cfg, err := Parse()
	if err != nil {
		t.Fatalf("Parse() failed: %v", err)
	}

	// Check that CLI overrides worked
	if cfg.TCP.RemoteIP != "10.0.0.50" {
		t.Errorf("CLI override failed: TCP.RemoteIP = %q, want %q", cfg.TCP.RemoteIP, "10.0.0.50")
	}
	if cfg.RTU.Baudrate != 115200 {
		t.Errorf("CLI override failed: RTU.Baudrate = %d, want %d", cfg.RTU.Baudrate, 115200)
	}
	if cfg.Server.LogLevel != "debug" {
		t.Errorf("CLI override failed: Server.LogLevel = %q, want %q", cfg.Server.LogLevel, "debug")
	}

	// Check that non-overridden values remain from YAML
	if cfg.TCP.RemotePort != 502 {
		t.Errorf("YAML value lost: TCP.RemotePort = %d, want %d", cfg.TCP.RemotePort, 502)
	}
	if cfg.RTU.Port != "/dev/ttyUSB0" {
		t.Errorf("YAML value lost: RTU.Port = %q, want %q", cfg.RTU.Port, "/dev/ttyUSB0")
	}
}

// Benchmark tests
func BenchmarkParseCSVInts(b *testing.B) {
	testCases := []string{
		"1,2,3,4,5",
		"100,101,102,103,104,105,106,107,108,109",
		"0,65535",
	}

	for _, tc := range testCases {
		b.Run(fmt.Sprintf("len_%d", len(strings.Split(tc, ","))), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_, err := parseCSVInts(tc)
				if err != nil {
					b.Fatalf("parseCSVInts failed: %v", err)
				}
			}
		})
	}
}

func BenchmarkLoadFromYAML(b *testing.B) {
	// Create a temporary YAML file
	tempFile, err := os.CreateTemp("", "bench_config_*.yaml")
	if err != nil {
		b.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tempFile.Name())

	yaml := `
tcp:
  remote_ip: "192.168.1.100"
  remote_port: 502
  unit_id: 1
  registers: [100, 101, 102, 103, 104]
  poll_interval: "5s"

rtu:
  port: "/dev/ttyUSB0"
  baudrate: 9600
  parity: "N"
  stop_bits: 1
  unit_id: 1

server:
  targets: [0, 1, 2, 3, 4]
  store_size: 1000
  log_level: "info"
`

	tempFile.WriteString(yaml)
	tempFile.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := LoadFromYAML(tempFile.Name())
		if err != nil {
			b.Fatalf("LoadFromYAML failed: %v", err)
		}
	}
}
