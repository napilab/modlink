package store

import (
	"sync"
	"testing"
)

func TestNewRegisterStore(t *testing.T) {
	tests := []struct {
		name         string
		size         int
		expectedSize int
	}{
		{"positive size", 100, 100},
		{"zero size", 0, 1000},
		{"negative size", -10, 1000},
		{"large size", 65536, 65536},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := NewRegisterStore(tt.size)
			if store.Size() != tt.expectedSize {
				t.Errorf("NewRegisterStore(%d).Size() = %d, want %d",
					tt.size, store.Size(), tt.expectedSize)
			}
		})
	}
}

func TestRegisterStore_Set(t *testing.T) {
	store := NewRegisterStore(10)

	tests := []struct {
		name     string
		addr     int
		value    uint16
		expected bool
	}{
		{"valid address start", 0, 1234, true},
		{"valid address middle", 5, 5678, true},
		{"valid address end", 9, 9999, true},
		{"negative address", -1, 1000, false},
		{"address out of bounds", 10, 2000, false},
		{"address far out of bounds", 100, 3000, false},
		{"zero value", 0, 0, true},
		{"max uint16 value", 1, 65535, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := store.Set(tt.addr, tt.value)
			if result != tt.expected {
				t.Errorf("Set(%d, %d) = %v, want %v",
					tt.addr, tt.value, result, tt.expected)
			}

			// If set was successful, verify the value was stored
			if tt.expected && result {
				values, ok := store.GetRange(tt.addr, 1)
				if !ok {
					t.Errorf("GetRange(%d, 1) failed after successful Set", tt.addr)
				} else if len(values) != 1 || values[0] != tt.value {
					t.Errorf("GetRange(%d, 1) = %v, want [%d]",
						tt.addr, values, tt.value)
				}
			}
		})
	}
}

func TestRegisterStore_GetRange(t *testing.T) {
	store := NewRegisterStore(10)

	// Initialize test data
	testData := map[int]uint16{
		0: 100,
		1: 200,
		2: 300,
		5: 600,
		9: 1000,
	}

	for addr, value := range testData {
		if !store.Set(addr, value) {
			t.Fatalf("Failed to set test data at address %d", addr)
		}
	}

	tests := []struct {
		name         string
		addr         int
		quantity     int
		expectedOk   bool
		expectedVals []uint16
	}{
		{"single register start", 0, 1, true, []uint16{100}},
		{"single register middle", 5, 1, true, []uint16{600}},
		{"single register end", 9, 1, true, []uint16{1000}},
		{"multiple registers", 0, 3, true, []uint16{100, 200, 300}},
		{"range with zeros", 2, 4, true, []uint16{300, 0, 0, 600}},
		{"full range", 0, 10, true, []uint16{100, 200, 300, 0, 0, 600, 0, 0, 0, 1000}},
		{"negative address", -1, 1, false, nil},
		{"zero quantity", 0, 0, false, nil},
		{"negative quantity", 0, -1, false, nil},
		{"address out of bounds", 10, 1, false, nil},
		{"quantity exceeds bounds", 5, 6, false, nil},
		{"address + quantity exceeds bounds", 9, 2, false, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values, ok := store.GetRange(tt.addr, tt.quantity)

			if ok != tt.expectedOk {
				t.Errorf("GetRange(%d, %d) ok = %v, want %v",
					tt.addr, tt.quantity, ok, tt.expectedOk)
			}

			if tt.expectedOk {
				if len(values) != len(tt.expectedVals) {
					t.Errorf("GetRange(%d, %d) returned %d values, want %d",
						tt.addr, tt.quantity, len(values), len(tt.expectedVals))
				} else {
					for i, expected := range tt.expectedVals {
						if values[i] != expected {
							t.Errorf("GetRange(%d, %d)[%d] = %d, want %d",
								tt.addr, tt.quantity, i, values[i], expected)
						}
					}
				}
			}
		})
	}
}

func TestRegisterStore_ConcurrentAccess(t *testing.T) {
	store := NewRegisterStore(1000)
	const numGoroutines = 10
	const numOperations = 100

	var wg sync.WaitGroup
	wg.Add(numGoroutines * 2) // readers and writers

	// Start concurrent writers
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < numOperations; j++ {
				addr := (id*numOperations + j) % 1000
				value := uint16(id*1000 + j)
				store.Set(addr, value)
			}
		}(i)
	}

	// Start concurrent readers
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < numOperations; j++ {
				addr := (id*numOperations + j) % 900 // Leave room for quantity
				quantity := 10
				store.GetRange(addr, quantity)
			}
		}(i)
	}

	wg.Wait()

	// Verify store is still functional after concurrent access
	if !store.Set(999, 12345) {
		t.Error("Store failed to set after concurrent access")
	}

	values, ok := store.GetRange(999, 1)
	if !ok || len(values) != 1 || values[0] != 12345 {
		t.Error("Store failed to get after concurrent access")
	}
}

func TestRegisterStore_DataIsolation(t *testing.T) {
	store := NewRegisterStore(10)

	// Set initial value
	store.Set(5, 1000)

	// Get a range that includes the value
	values1, ok1 := store.GetRange(3, 5)
	if !ok1 {
		t.Fatal("Failed to get initial range")
	}

	// Modify the returned slice
	values1[2] = 9999 // This should not affect the store

	// Get the same range again
	values2, ok2 := store.GetRange(3, 5)
	if !ok2 {
		t.Fatal("Failed to get second range")
	}

	// Verify the store was not affected by modifying the first returned slice
	if values2[2] != 1000 {
		t.Errorf("Store data was modified by changing returned slice: got %d, want 1000", values2[2])
	}
}

func TestRegisterStore_Size(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{"small store", 1},
		{"medium store", 1000},
		{"large store", 65536},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := NewRegisterStore(tt.size)
			if store.Size() != tt.size {
				t.Errorf("Size() = %d, want %d", store.Size(), tt.size)
			}
		})
	}
}

func TestNewIR_DeprecatedCompatibility(t *testing.T) {
	// Test that the deprecated function still works
	store := NewIR(100)

	if store.Size() != 100 {
		t.Errorf("NewIR(100).Size() = %d, want 100", store.Size())
	}

	// Verify it behaves like NewRegisterStore
	if !store.Set(50, 1234) {
		t.Error("NewIR store failed to set value")
	}

	values, ok := store.GetRange(50, 1)
	if !ok || len(values) != 1 || values[0] != 1234 {
		t.Error("NewIR store failed to get value")
	}
}

// Benchmark tests for performance verification
func BenchmarkRegisterStore_Set(b *testing.B) {
	store := NewRegisterStore(10000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		store.Set(i%10000, uint16(i))
	}
}

func BenchmarkRegisterStore_GetRange(b *testing.B) {
	store := NewRegisterStore(10000)

	// Initialize with some data
	for i := 0; i < 1000; i++ {
		store.Set(i, uint16(i))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		store.GetRange(i%9000, 100)
	}
}

func BenchmarkRegisterStore_ConcurrentAccess(b *testing.B) {
	store := NewRegisterStore(10000)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			if i%2 == 0 {
				store.Set(i%10000, uint16(i))
			} else {
				store.GetRange(i%9000, 100)
			}
			i++
		}
	})
}
