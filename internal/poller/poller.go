package poller

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"time"

	"gitlab.nnz-ipc.net/pub/modlink/internal/store"
	"gitlab.nnz-ipc.net/pub/modlink/internal/tcp"
)

// Poller continuously polls TCP registers and updates the local store
type Poller struct {
	client     tcp.ModbusClient
	tcpRegs    []int
	targetRegs []int
	unitID     byte
	interval   time.Duration
	store      store.RegisterSetter
	logger     *slog.Logger
}

func NewPoller(
	client tcp.ModbusClient,
	tcpRegs, targetRegs []int,
	unitID byte,
	interval time.Duration,
	store store.RegisterSetter,
	logger *slog.Logger,
) *Poller {
	return &Poller{
		client:     client,
		tcpRegs:    tcpRegs,
		targetRegs: targetRegs,
		unitID:     unitID,
		interval:   interval,
		store:      store,
		logger:     logger,
	}
}

func (p *Poller) Run(ctx context.Context) error {
	if len(p.tcpRegs) != len(p.targetRegs) {
		return fmt.Errorf("TCP registers count (%d) must match target registers count (%d)",
			len(p.tcpRegs), len(p.targetRegs))
	}

	if len(p.tcpRegs) == 0 {
		return fmt.Errorf("no registers configured for polling")
	}

	// Reading contiguous register ranges is more efficient than individual reads
	regs := append([]int(nil), p.tcpRegs...)
	sort.Ints(regs)
	minReg := regs[0]
	maxReg := regs[len(regs)-1]
	quantity := 1
	if maxReg > minReg {
		quantity = maxReg - minReg + 1
	}

	p.logger.Info("Starting TCP poller",
		slog.Int("unit_id", int(p.unitID)),
		slog.Int("min_register", minReg),
		slog.Int("max_register", maxReg),
		slog.Int("quantity", quantity),
		slog.Duration("interval", p.interval),
	)

	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	// Perform initial poll to populate store immediately
	if err := p.pollCycle(ctx, minReg, quantity); err != nil {
		p.logger.Error("Initial poll failed", slog.String("error", err.Error()))
	}

	for {
		select {
		case <-ctx.Done():
			p.logger.Info("TCP poller stopped", slog.String("reason", ctx.Err().Error()))
			return ctx.Err()

		case <-ticker.C:
			if err := p.pollCycle(ctx, minReg, quantity); err != nil {
				p.logger.Error("Poll cycle failed", slog.String("error", err.Error()))
				// Continue polling despite errors to maintain resilience
			}
		}
	}
}

func (p *Poller) pollCycle(ctx context.Context, start, quantity int) error {
	// Prevent individual polls from blocking indefinitely
	pollCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	p.logger.Debug("Starting poll cycle",
		slog.Int("start", start),
		slog.Int("quantity", quantity),
	)

	values, err := p.client.ReadHoldingRegisters(pollCtx, p.unitID, start, quantity)
	if err != nil {
		return fmt.Errorf("failed to read TCP registers %d-%d: %w", start, start+quantity-1, err)
	}

	p.logger.Debug("TCP read completed",
		slog.Int("values_count", len(values)),
	)

	// Map specific TCP registers to their configured target locations
	for i, tcpReg := range p.tcpRegs {
		targetReg := p.targetRegs[i]

		// Calculate the register's position within the read buffer
		if tcpReg < start || tcpReg >= start+quantity {
			p.logger.Warn("TCP register outside read window",
				slog.Int("tcp_register", tcpReg),
				slog.Int("start", start),
				slog.Int("quantity", quantity),
			)
			continue
		}

		offset := tcpReg - start
		value := values[offset]

		if !p.store.Set(targetReg, value) {
			p.logger.Error("Failed to store register value",
				slog.Int("target_register", targetReg),
				slog.Int("value", int(value)),
			)
			continue
		}

		p.logger.Debug("Register mapped successfully",
			slog.Int("tcp_register", tcpReg),
			slog.Int("target_register", targetReg),
			slog.Int("value", int(value)),
		)
	}

	return nil
}
