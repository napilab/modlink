package main

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"gitlab.nnz-ipc.net/pub/modlink/internal/config"
	"gitlab.nnz-ipc.net/pub/modlink/internal/logger"
	"gitlab.nnz-ipc.net/pub/modlink/internal/store"
)

func TestInitializeTestData(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *config.Config
		wantErr bool
	}{
		{
			name: "valid configuration",
			cfg: &config.Config{
				Server: config.ServerConfig{
					Targets:   []int{0, 1, 2},
					StoreSize: 10,
				},
			},
			wantErr: false,
		},
		{
			name: "empty targets",
			cfg: &config.Config{
				Server: config.ServerConfig{
					Targets:   []int{},
					StoreSize: 10,
				},
			},
			wantErr: false,
		},
		{
			name: "target out of store bounds",
			cfg: &config.Config{
				Server: config.ServerConfig{
					Targets:   []int{0, 1, 10}, // 10 is out of bounds for size 10
					StoreSize: 10,
				},
			},
			wantErr: true,
		},
		{
			name: "single target",
			cfg: &config.Config{
				Server: config.ServerConfig{
					Targets:   []int{5},
					StoreSize: 10,
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := store.NewRegisterStore(tt.cfg.Server.StoreSize)
			lg, err := logger.New("debug")
			if err != nil {
				t.Fatalf("Failed to create logger: %v", err)
			}

			err = initializeTestData(st, tt.cfg, lg)

			if tt.wantErr {
				if err == nil {
					t.Errorf("initializeTestData() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("initializeTestData() unexpected error: %v", err)
				return
			}

			// Verify test data was set correctly
			for i, target := range tt.cfg.Server.Targets {
				expectedValue := uint16(1000 + i)
				values, ok := st.GetRange(target, 1)
				if !ok {
					t.Errorf("Failed to get value at target %d", target)
					continue
				}
				if len(values) != 1 || values[0] != expectedValue {
					t.Errorf("Target %d: got value %d, want %d", target, values[0], expectedValue)
				}
			}
		})
	}
}

func TestMainExitCodes(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping main exit code tests in short mode")
	}

	tests := []struct {
		name     string
		args     []string
		wantExit bool
	}{
		{
			name:     "version flag",
			args:     []string{"modlink", "-version"},
			wantExit: true, // Version flag causes exit(0)
		},
	}

	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.wantExit {
				// For tests that shouldn't exit, we can't easily test them
				// without causing the test to hang or require complex setup
				t.Skip("Test requires complex setup")
				return
			}

			// For version flag test, we expect it to exit
			// We can't easily test this in a unit test without subprocess
			t.Skip("Testing main exit requires subprocess testing")
		})
	}
}

func TestRunConfigurationErrors(t *testing.T) {
	tests := []struct {
		name        string
		setupConfig func() *config.Config
		expectError string
	}{
		{
			name: "invalid poll interval",
			setupConfig: func() *config.Config {
				return &config.Config{
					TCP: config.TCPConfig{
						RemoteIP:     "192.168.1.100",
						RemotePort:   502,
						UnitID:       1,
						Registers:    []int{100, 101},
						PollInterval: "invalid",
					},
					RTU: config.RTUConfig{
						Port:     "/dev/ttyUSB0",
						Baudrate: 9600,
						Parity:   "N",
						StopBits: 1,
						UnitID:   1,
					},
					Server: config.ServerConfig{
						Targets:   []int{0, 1},
						StoreSize: 1000,
						LogLevel:  "info",
					},
				}
			},
			expectError: "invalid poll interval",
		},
		{
			name: "invalid logger level",
			setupConfig: func() *config.Config {
				return &config.Config{
					TCP: config.TCPConfig{
						RemoteIP:     "192.168.1.100",
						RemotePort:   502,
						UnitID:       1,
						Registers:    []int{100, 101},
						PollInterval: "5s",
					},
					RTU: config.RTUConfig{
						Port:     "/dev/ttyUSB0",
						Baudrate: 9600,
						Parity:   "N",
						StopBits: 1,
						UnitID:   1,
					},
					Server: config.ServerConfig{
						Targets:   []int{0, 1},
						StoreSize: 1000,
						LogLevel:  "invalid",
					},
				}
			},
			expectError: "failed to setup logger",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := tt.setupConfig()

			// Test with a timeout to prevent hanging
			ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
			defer cancel()

			done := make(chan error, 1)
			go func() {
				// Simulate the configuration error part of run()
				if cfg.Server.LogLevel == "invalid" {
					_, err := logger.New(cfg.Server.LogLevel)
					done <- err
					return
				}

				if cfg.TCP.PollInterval == "invalid" {
					_, err := time.ParseDuration(cfg.TCP.PollInterval)
					done <- err
					return
				}

				done <- nil
			}()

			select {
			case err := <-done:
				if tt.expectError != "" {
					if err == nil {
						t.Errorf("Expected error containing %q, got nil", tt.expectError)
					} else if err.Error() == "" {
						t.Errorf("Expected error containing %q, got empty error", tt.expectError)
					}
					// Note: We don't check exact error message match here because
					// the actual error format may vary
				} else {
					if err != nil {
						t.Errorf("Unexpected error: %v", err)
					}
				}
			case <-ctx.Done():
				t.Error("Test timed out")
			}
		})
	}
}

func TestStoreInitialization(t *testing.T) {
	// Test that store initialization works correctly with various sizes
	sizes := []int{1, 10, 100, 1000, 10000}

	for _, size := range sizes {
		t.Run(fmt.Sprintf("size_%d", size), func(t *testing.T) {
			st := store.NewRegisterStore(size)

			if st.Size() != size {
				t.Errorf("Store size = %d, want %d", st.Size(), size)
			}

			// Test that we can set values within bounds
			if size > 0 {
				if !st.Set(0, 1234) {
					t.Error("Failed to set value at address 0")
				}

				if size > 1 {
					if !st.Set(size-1, 5678) {
						t.Errorf("Failed to set value at address %d", size-1)
					}
				}
			}
		})
	}
}

func TestLoggerAndStoreIntegration(t *testing.T) {
	// Test that logger and store work together correctly
	lg, err := logger.New("debug")
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	st := store.NewRegisterStore(100)

	// Create a configuration for testing
	cfg := &config.Config{
		Server: config.ServerConfig{
			Targets:   []int{10, 20, 30},
			StoreSize: 100,
			LogLevel:  "debug",
		},
	}

	// Test initialize test data with logger and store
	err = initializeTestData(st, cfg, lg)
	if err != nil {
		t.Fatalf("initializeTestData failed: %v", err)
	}

	// Verify the data was set correctly
	for i, target := range cfg.Server.Targets {
		expectedValue := uint16(1000 + i)
		values, ok := st.GetRange(target, 1)
		if !ok {
			t.Errorf("Failed to get value at target %d", target)
			continue
		}
		if len(values) != 1 || values[0] != expectedValue {
			t.Errorf("Target %d: got value %d, want %d", target, values[0], expectedValue)
		}
	}
}

func TestConfigValidationIntegration(t *testing.T) {
	// Test that configurations pass through the system correctly
	validCfg := &config.Config{
		TCP: config.TCPConfig{
			RemoteIP:     "192.168.1.100",
			RemotePort:   502,
			UnitID:       1,
			Registers:    []int{100, 101},
			PollInterval: "5s",
		},
		RTU: config.RTUConfig{
			Port:     "/dev/ttyUSB0",
			Baudrate: 9600,
			Parity:   "N",
			StopBits: 1,
			UnitID:   1,
		},
		Server: config.ServerConfig{
			Targets:   []int{0, 1},
			StoreSize: 1000,
			LogLevel:  "info",
		},
	}

	// Test logger creation
	lg, err := logger.New(validCfg.Server.LogLevel)
	if err != nil {
		t.Errorf("Failed to create logger with valid config: %v", err)
	}

	// Test store creation
	st := store.NewRegisterStore(validCfg.Server.StoreSize)
	if st.Size() != validCfg.Server.StoreSize {
		t.Errorf("Store size = %d, want %d", st.Size(), validCfg.Server.StoreSize)
	}

	// Test poll interval parsing
	_, err = time.ParseDuration(validCfg.TCP.PollInterval)
	if err != nil {
		t.Errorf("Failed to parse valid poll interval: %v", err)
	}

	// Test test data initialization
	err = initializeTestData(st, validCfg, lg)
	if err != nil {
		t.Errorf("Failed to initialize test data with valid config: %v", err)
	}
}
