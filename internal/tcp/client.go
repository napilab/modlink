package tcp

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/goburrow/modbus"
)

type ModbusClient interface {
	ReadHoldingRegisters(ctx context.Context, unitID byte, start, quantity int) ([]uint16, error)
	Close() error
}

// client wraps goburrow/modbus with timeout and context support
type client struct {
	addr    string
	timeout time.Duration
	logger  *slog.Logger
}

func NewClient(ip string, port int, logger *slog.Logger) ModbusClient {
	return &client{
		addr:    fmt.Sprintf("%s:%d", ip, port),
		timeout: 10 * time.Second,
		logger:  logger,
	}
}

func (c *client) ReadHoldingRegisters(ctx context.Context, unitID byte, start, quantity int) ([]uint16, error) {
	if quantity <= 0 || quantity > 125 {
		return nil, fmt.Errorf("quantity out of range: %d (must be 1-125)", quantity)
	}

	if unitID < 1 || unitID > 247 {
		return nil, fmt.Errorf("unit ID out of range: %d (must be 1-247)", unitID)
	}

	c.logger.Debug("TCP connection attempt",
		slog.String("address", c.addr),
		slog.Int("unit_id", int(unitID)),
		slog.Int("start", start),
		slog.Int("quantity", quantity),
	)

	handler := modbus.NewTCPClientHandler(c.addr)
	handler.Timeout = c.timeout
	handler.SlaveId = unitID

	// Respect context deadline to avoid hanging requests
	if deadline, ok := ctx.Deadline(); ok {
		timeUntilDeadline := time.Until(deadline)
		if timeUntilDeadline < handler.Timeout {
			handler.Timeout = timeUntilDeadline
		}
	}

	client := modbus.NewClient(handler)

	if err := handler.Connect(); err != nil {
		c.logger.Error("TCP connection failed",
			slog.String("address", c.addr),
			slog.String("error", err.Error()),
		)
		return nil, fmt.Errorf("failed to connect to %s: %w", c.addr, err)
	}
	defer func() {
		if err := handler.Close(); err != nil {
			c.logger.Error("Failed to close TCP handler",
				slog.String("address", c.addr),
				slog.String("error", err.Error()),
			)
		}
	}()

	c.logger.Debug("TCP connection established", slog.String("address", c.addr))

	// Check for context cancellation before proceeding
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	c.logger.Debug("Reading holding registers",
		slog.Int("unit_id", int(unitID)),
		slog.Int("start", start),
		slog.Int("quantity", quantity),
	)

	results, err := client.ReadHoldingRegisters(uint16(start), uint16(quantity))
	if err != nil {
		c.logger.Error("TCP read failed",
			slog.String("address", c.addr),
			slog.Int("unit_id", int(unitID)),
			slog.Int("start", start),
			slog.Int("quantity", quantity),
			slog.String("error", err.Error()),
		)
		return nil, fmt.Errorf("failed to read holding registers: %w", err)
	}

	// Response length validation protects against malformed responses
	if len(results) != quantity*2 {
		return nil, fmt.Errorf("unexpected response length: got %d bytes, expected %d", len(results), quantity*2)
	}

	values := make([]uint16, quantity)
	for i := 0; i < quantity; i++ {
		// Modbus TCP uses big-endian byte order
		values[i] = uint16(results[i*2])<<8 | uint16(results[i*2+1])
	}

	c.logger.Debug("TCP read successful",
		slog.String("address", c.addr),
		slog.Int("unit_id", int(unitID)),
		slog.Int("values_count", len(values)),
		slog.Any("values", values),
	)

	return values, nil
}

// Close is a no-op since connections are opened per request to avoid
// connection management complexity
func (c *client) Close() error {
	c.logger.Debug("TCP client closed")
	return nil
}
