package version

import (
	"encoding/json"
	"runtime"
	"strings"
	"testing"
)

func TestGet(t *testing.T) {
	info := Get()

	// Test that all fields are populated
	if info.Version == "" {
		t.Error("Version should not be empty")
	}
	if info.Commit == "" {
		t.Error("Commit should not be empty")
	}
	if info.Date == "" {
		t.Error("Date should not be empty")
	}
	if info.BuildMode == "" {
		t.Error("BuildMode should not be empty")
	}
	if info.GoVersion == "" {
		t.Error("GoVersion should not be empty")
	}
	if info.Platform == "" {
		t.Error("Platform should not be empty")
	}

	// Test GoVersion format (should start with "go")
	if !strings.HasPrefix(info.GoVersion, "go") {
		t.Errorf("GoVersion should start with 'go', got: %s", info.GoVersion)
	}

	// Test Platform format (should be OS/ARCH)
	platformParts := strings.Split(info.Platform, "/")
	if len(platformParts) != 2 {
		t.Errorf("Platform should be in format 'OS/ARCH', got: %s", info.Platform)
	}

	// Verify GoVersion matches runtime
	if info.GoVersion != runtime.Version() {
		t.Errorf("GoVersion = %s, want %s", info.GoVersion, runtime.Version())
	}

	// Verify Platform matches runtime
	expectedPlatform := runtime.GOOS + "/" + runtime.GOARCH
	if info.Platform != expectedPlatform {
		t.Errorf("Platform = %s, want %s", info.Platform, expectedPlatform)
	}
}

func TestGetDefaults(t *testing.T) {
	info := Get()

	// Test default values (when not built with ldflags)
	if info.Version != "dev" {
		t.Logf("Version is %s (expected 'dev' for development builds)", info.Version)
	}
	if info.Commit != "unknown" {
		t.Logf("Commit is %s (expected 'unknown' for development builds)", info.Commit)
	}
	if info.Date != "unknown" {
		t.Logf("Date is %s (expected 'unknown' for development builds)", info.Date)
	}
	if info.BuildMode != "unknown" {
		t.Logf("BuildMode is %s (expected 'unknown' for development builds)", info.BuildMode)
	}
}

func TestInfoString(t *testing.T) {
	info := Get()
	str := info.String()

	// Test that the string contains all expected components
	expectedComponents := []string{
		info.Version,
		info.Commit,
		info.Date,
		info.BuildMode,
		info.GoVersion,
		info.Platform,
	}

	for _, component := range expectedComponents {
		if !strings.Contains(str, component) {
			t.Errorf("String() should contain %q, got: %s", component, str)
		}
	}

	// Test basic format structure
	if !strings.Contains(str, " (") || !strings.Contains(str, ") built on ") {
		t.Errorf("String() format is unexpected, got: %s", str)
	}
}

func TestShort(t *testing.T) {
	short := Short()
	info := Get()

	if short != info.Version {
		t.Errorf("Short() = %s, want %s", short, info.Version)
	}

	// For development builds, this should be "dev"
	if short != "dev" {
		t.Logf("Short() is %s (expected 'dev' for development builds)", short)
	}
}

func TestFull(t *testing.T) {
	full := Full()
	info := Get()
	expected := info.String()

	if full != expected {
		t.Errorf("Full() = %s, want %s", full, expected)
	}

	// Test that Full() contains comprehensive information
	expectedSubstrings := []string{
		"built on",
		"with",
		"for",
	}

	for _, substring := range expectedSubstrings {
		if !strings.Contains(full, substring) {
			t.Errorf("Full() should contain %q, got: %s", substring, full)
		}
	}
}

func TestInfoJSONSerialization(t *testing.T) {
	info := Get()

	// Test JSON marshaling
	jsonData, err := json.Marshal(info)
	if err != nil {
		t.Fatalf("Failed to marshal Info to JSON: %v", err)
	}

	// Test JSON unmarshaling
	var unmarshaledInfo Info
	if err := json.Unmarshal(jsonData, &unmarshaledInfo); err != nil {
		t.Fatalf("Failed to unmarshal Info from JSON: %v", err)
	}

	// Compare original and unmarshaled
	if info.Version != unmarshaledInfo.Version {
		t.Errorf("Version mismatch after JSON round-trip: %s != %s", info.Version, unmarshaledInfo.Version)
	}
	if info.Commit != unmarshaledInfo.Commit {
		t.Errorf("Commit mismatch after JSON round-trip: %s != %s", info.Commit, unmarshaledInfo.Commit)
	}
	if info.Date != unmarshaledInfo.Date {
		t.Errorf("Date mismatch after JSON round-trip: %s != %s", info.Date, unmarshaledInfo.Date)
	}
	if info.BuildMode != unmarshaledInfo.BuildMode {
		t.Errorf("BuildMode mismatch after JSON round-trip: %s != %s", info.BuildMode, unmarshaledInfo.BuildMode)
	}
	if info.GoVersion != unmarshaledInfo.GoVersion {
		t.Errorf("GoVersion mismatch after JSON round-trip: %s != %s", info.GoVersion, unmarshaledInfo.GoVersion)
	}
	if info.Platform != unmarshaledInfo.Platform {
		t.Errorf("Platform mismatch after JSON round-trip: %s != %s", info.Platform, unmarshaledInfo.Platform)
	}
}

func TestInfoStringConsistency(t *testing.T) {
	// Test that multiple calls return consistent results
	info1 := Get()
	info2 := Get()

	if info1.Version != info2.Version {
		t.Errorf("Get() version inconsistent: %s != %s", info1.Version, info2.Version)
	}
	if info1.Commit != info2.Commit {
		t.Errorf("Get() commit inconsistent: %s != %s", info1.Commit, info2.Commit)
	}
	if info1.Date != info2.Date {
		t.Errorf("Get() date inconsistent: %s != %s", info1.Date, info2.Date)
	}
	if info1.BuildMode != info2.BuildMode {
		t.Errorf("Get() buildMode inconsistent: %s != %s", info1.BuildMode, info2.BuildMode)
	}

	// GoVersion and Platform should always be consistent as they come from runtime
	if info1.GoVersion != info2.GoVersion {
		t.Errorf("Get() goVersion inconsistent: %s != %s", info1.GoVersion, info2.GoVersion)
	}
	if info1.Platform != info2.Platform {
		t.Errorf("Get() platform inconsistent: %s != %s", info1.Platform, info2.Platform)
	}

	// String representations should also be consistent
	if info1.String() != info2.String() {
		t.Errorf("Info.String() inconsistent:\n%s\n!=\n%s", info1.String(), info2.String())
	}
}

func TestPlatformFormat(t *testing.T) {
	info := Get()

	// Test that platform follows expected format
	parts := strings.Split(info.Platform, "/")
	if len(parts) != 2 {
		t.Errorf("Platform should have format 'OS/ARCH', got: %s", info.Platform)
		return
	}

	os := parts[0]
	arch := parts[1]

	// Test OS part
	validOS := []string{"linux", "darwin", "windows", "freebsd", "openbsd", "netbsd", "dragonfly", "solaris", "android", "plan9"}
	osValid := false
	for _, validOSName := range validOS {
		if os == validOSName {
			osValid = true
			break
		}
	}
	if !osValid {
		t.Logf("Unexpected OS in platform: %s (this might be a new or less common OS)", os)
	}

	// Test ARCH part
	validArch := []string{"386", "amd64", "arm", "arm64", "ppc64", "ppc64le", "mips", "mipsle", "mips64", "mips64le", "s390x", "riscv64", "wasm"}
	archValid := false
	for _, validArchName := range validArch {
		if arch == validArchName {
			archValid = true
			break
		}
	}
	if !archValid {
		t.Logf("Unexpected architecture in platform: %s (this might be a new or less common architecture)", arch)
	}
}

func TestGoVersionFormat(t *testing.T) {
	info := Get()

	// GoVersion should start with "go" followed by version number
	if !strings.HasPrefix(info.GoVersion, "go") {
		t.Errorf("GoVersion should start with 'go', got: %s", info.GoVersion)
	}

	// Should contain a version number pattern
	if len(info.GoVersion) < 4 { // "go1.x" minimum
		t.Errorf("GoVersion seems too short: %s", info.GoVersion)
	}
}

// Example test showing usage patterns
func ExampleGet() {
	info := Get()

	// Access individual fields
	_ = info.Version
	_ = info.Commit
	_ = info.GoVersion

	// Get formatted string
	_ = info.String()
}

func ExampleShort() {
	version := Short()
	_ = version // Use the version string
}

func ExampleFull() {
	fullVersion := Full()
	_ = fullVersion // Use the full version information
}

// Benchmark tests
func BenchmarkGet(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Get()
	}
}

func BenchmarkInfoString(b *testing.B) {
	info := Get()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = info.String()
	}
}

func BenchmarkShort(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Short()
	}
}

func BenchmarkFull(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Full()
	}
}
