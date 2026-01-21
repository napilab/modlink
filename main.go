package main

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gitlab.nnz-ipc.net/pub/modlink/internal/config"
	"gitlab.nnz-ipc.net/pub/modlink/internal/logger"
	"gitlab.nnz-ipc.net/pub/modlink/internal/poller"
	"gitlab.nnz-ipc.net/pub/modlink/internal/rtu"
	"gitlab.nnz-ipc.net/pub/modlink/internal/store"
	"gitlab.nnz-ipc.net/pub/modlink/internal/tcp"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Parse()
	if err != nil {
		return fmt.Errorf("failed to parse configuration: %w", err)
	}

	lg, err := logger.New(cfg.Server.LogLevel)
	if err != nil {
		return fmt.Errorf("failed to setup logger: %w", err)
	}

	// Test mode: skip TCP configuration logging
	if cfg.Server.TestTargets > 0 {
		lg.Info("Starting RTU Modbus Bridge in TEST MODE",
			slog.String("rtu_port", cfg.RTU.Port),
			slog.Int("rtu_baudrate", cfg.RTU.Baudrate),
			slog.Int("test_targets", cfg.Server.TestTargets),
		)
	} else {
		lg.Info("Starting RTU Modbus Bridge",
			slog.String("tcp_ip", cfg.TCP.RemoteIP),
			slog.Int("tcp_port", cfg.TCP.RemotePort),
			slog.String("rtu_port", cfg.RTU.Port),
			slog.Int("rtu_baudrate", cfg.RTU.Baudrate),
			slog.String("poll_interval", cfg.TCP.PollInterval),
		)
	}

	// Context cancellation provides graceful shutdown coordination across all components
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	st := store.NewRegisterStore(cfg.Server.StoreSize)
	lg.Info("Initialized register store", slog.Int("size", cfg.Server.StoreSize))

	// Initialize test data only in debug mode for development and troubleshooting
	if cfg.Server.LogLevel == "debug" {
		if err := initializeTestData(st, cfg, lg); err != nil {
			return fmt.Errorf("failed to initialize test data: %w", err)
		}
	}

	pollerDone := make(chan error, 1)

	// Run test data generator OR TCP poller based on mode
	if cfg.Server.TestTargets > 0 {
		go func() {
			pollerDone <- runTestMode(ctx, st, cfg.Server.TestTargets, lg)
		}()
	} else {
		pollInterval, err := time.ParseDuration(cfg.TCP.PollInterval)
		if err != nil {
			return fmt.Errorf("invalid poll interval '%s': %w", cfg.TCP.PollInterval, err)
		}

		tcpClient := tcp.NewClient(cfg.TCP.RemoteIP, cfg.TCP.RemotePort, lg)
		p := poller.NewPoller(tcpClient, cfg.TCP.Registers, cfg.Server.Targets, cfg.TCP.UnitID, pollInterval, st, lg)

		go func() {
			pollerDone <- p.Run(ctx)
		}()
	}

	rtuServer := rtu.NewServer(cfg.RTU, st, lg)

	serverDone := make(chan error, 1)
	go func() {
		serverDone <- rtuServer.Run(ctx)
	}()

	// Use buffered channel to prevent signal delivery race conditions
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	lg.Info("RTU Modbus Bridge started successfully")

	// Block until shutdown signal or component failure
	select {
	case sig := <-sigChan:
		lg.Info("Received shutdown signal", slog.String("signal", sig.String()))
		cancel()

		// Allow components time to cleanup before force termination
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()

		select {
		case <-shutdownCtx.Done():
			lg.Warn("Graceful shutdown timed out")
		case <-pollerDone:
			lg.Info("TCP poller stopped")
		case <-serverDone:
			lg.Info("RTU server stopped")
		}

	case err := <-pollerDone:
		cancel()
		if err != nil {
			return fmt.Errorf("TCP poller failed: %w", err)
		}

	case err := <-serverDone:
		cancel()
		if err != nil {
			return fmt.Errorf("RTU server failed: %w", err)
		}
	}

	lg.Info("RTU Modbus Bridge stopped")
	return nil
}

// initializeTestData provides fallback values for development and debugging
// This function should only be called in debug mode to avoid polluting production data
func initializeTestData(st store.RegisterStore, cfg *config.Config, lg *slog.Logger) error {
	for i, target := range cfg.Server.Targets {
		testValue := uint16(1000 + i)
		if !st.Set(target, testValue) {
			return fmt.Errorf("failed to initialize test data at register %d", target)
		}
	}

	if len(cfg.Server.Targets) > 0 {
		lg.Debug("Initialized test data in registers",
			slog.Any("targets", cfg.Server.Targets),
			slog.Int("count", len(cfg.Server.Targets)),
		)
	}

	return nil
}

// runTestMode generates random values into the first N registers
func runTestMode(ctx context.Context, st store.RegisterStore, targetCount int, lg *slog.Logger) error {
	lg.Info("Starting test mode data generator",
		slog.Int("target_count", targetCount),
		slog.String("value_range", "1-99"),
		slog.String("interval", "1s"),
	)

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			lg.Info("Test mode generator stopped", slog.String("reason", ctx.Err().Error()))
			return ctx.Err()

		case <-ticker.C:
			for i := 0; i < targetCount; i++ {
				randomValue := uint16(rand.IntN(99) + 1)
				if !st.Set(i, randomValue) {
					lg.Error("Failed to set test value",
						slog.Int("register", i),
						slog.Int("value", int(randomValue)),
					)
					continue
				}

				lg.Debug("Generated test value",
					slog.Int("register", i),
					slog.Int("value", int(randomValue)),
				)
			}

			lg.Debug("Test cycle completed", slog.Int("registers_updated", targetCount))
		}
	}
}
