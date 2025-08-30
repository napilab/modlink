package store

import (
	"log/slog"
	"sync"
)

type RegisterGetter interface {
	GetRange(addr, quantity int) ([]uint16, bool)
	Size() int
}

type RegisterSetter interface {
	Set(addr int, val uint16) bool
}

type RegisterStore interface {
	RegisterGetter
	RegisterSetter
}

// registersStore provides thread-safe access to 16-bit Modbus register values
type registersStore struct {
	mu   sync.RWMutex
	regs []uint16
}

func NewRegisterStore(size int) RegisterStore {
	if size <= 0 {
		size = 1000 // Reasonable default for most Modbus applications
	}
	return &registersStore{
		regs: make([]uint16, size),
	}
}

func (s *registersStore) Size() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.regs)
}

func (s *registersStore) Set(addr int, val uint16) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if addr < 0 || addr >= len(s.regs) {
		slog.Debug("Register set failed: address out of bounds",
			slog.Int("addr", addr),
			slog.Int("store_size", len(s.regs)),
		)
		return false
	}

	s.regs[addr] = val
	slog.Debug("Register set successful",
		slog.Int("addr", addr),
		slog.Int("value", int(val)),
	)
	return true
}

func (s *registersStore) GetRange(addr, quantity int) ([]uint16, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	slog.Debug("Register range request",
		slog.Int("addr", addr),
		slog.Int("quantity", quantity),
		slog.Int("store_size", len(s.regs)),
	)

	if addr < 0 || quantity <= 0 || addr+quantity > len(s.regs) {
		slog.Debug("Register range failed: out of bounds",
			slog.Int("addr", addr),
			slog.Int("quantity", quantity),
			slog.Int("store_size", len(s.regs)),
		)
		return nil, false
	}

	// Copy prevents data races if caller modifies the returned slice
	result := make([]uint16, quantity)
	copy(result, s.regs[addr:addr+quantity])

	slog.Debug("Register range successful",
		slog.Int("addr", addr),
		slog.Int("quantity", quantity),
		slog.Any("values", result),
	)

	return result, true
}

// NewIR maintains compatibility with legacy code that expected an "IR" store
// Deprecated: Use NewRegisterStore instead
func NewIR(size int) RegisterStore {
	return NewRegisterStore(size)
}
