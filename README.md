# RTU Modbus Bridge (modlink)

A high-performance Modbus bridge that polls TCP devices and serves the data via RTU serial interface. This allows legacy RTU devices and software to access data from modern TCP-enabled Modbus devices.

## Features

- **TCP to RTU Bridge**: Polls Modbus TCP devices and serves data over serial RTU interface
- **YAML Configuration**: Full support for YAML configuration files with command line override capability
- **Flexible Register Mapping**: Map any TCP holding registers to any RTU input/holding registers with 1:1 mapping
- **Structured Logging**: Configurable log levels (debug, info, warn, error) using Go's slog
- **Graceful Shutdown**: Proper context-based cancellation and resource cleanup with configurable timeout
- **Concurrent Operation**: TCP polling and RTU server run concurrently for optimal performance
- **Version Information**: Built-in version reporting with build metadata
- **Professional Architecture**: Clean interfaces, proper error handling, and comprehensive validation
- **Test Data Initialization**: Automatic test data population for initial verification
- **Cross-Platform Support**: Pre-built binaries for Linux, Windows, and macOS (AMD64/ARM64)
- **Systemd Integration**: Service file included for Linux deployment

## Installation

### Prerequisites

- Go 1.25 or later
- Access to the target Modbus TCP device
- Serial port for RTU interface

### From Source

```bash
git clone https://gitlab.nnz-ipc.net/pub/modlink.git
cd modlink
go build -o modlink
```

### Pre-built Binaries

Download the latest release from the releases page and extract the appropriate binary for your platform:

- Linux (AMD64/ARM64)
- Windows (AMD64/ARM64)
- macOS (AMD64/ARM64)

### Using Makefile

```bash
# Development build with debug symbols
make dev

# Run tests
make test

# Run tests with coverage
make test-coverage

# Build release binaries for all platforms
make release

# Create distribution archives
make archive
```

### Build with Version Information

```bash
# Manual build with version info
go build -ldflags="-X 'gitlab.nnz-ipc.net/pub/modlink/version.version=v1.0.0' \
                   -X 'gitlab.nnz-ipc.net/pub/modlink/version.commit=$(git rev-parse --short HEAD)' \
                   -X 'gitlab.nnz-ipc.net/pub/modlink/version.date=$(date -u +%Y-%m-%dT%H:%M:%SZ)'" \
         -o modlink
```

## Usage

### Getting Version Information

```bash
# Show version information
./modlink -version

# Output example:
# RTU Modbus Bridge v0.1.0
# Commit: 6e2ecc4
# Built: 2024-08-30T15:23:45Z
# Go version: go1.25
# Platform: darwin/arm64
```

### Configuration Methods

RTU Modbus Bridge supports two configuration methods:

1. **YAML Configuration File** (recommended for production)
2. **Command Line Arguments** (good for quick testing)

Command line arguments take priority over YAML configuration values.

### YAML Configuration

Create a configuration file (default: `modlink.yaml`):

```yaml
# TCP configuration for remote Modbus TCP device polling
tcp:
  remote_ip: "192.168.1.100"
  remote_port: 502
  unit_id: 1
  registers: [100, 101, 102, 103, 104]
  poll_interval: "5s"

# RTU configuration for local serial Modbus RTU server
rtu:
  port: "/dev/ttyUSB0"
  baudrate: 9600
  parity: "N"
  stop_bits: 1
  unit_id: 1

# General server configuration
server:
  targets: [0, 1, 2, 3, 4]
  store_size: 1000
  log_level: "info"
```

Run with YAML configuration:

```bash
# Use default config file (modlink.yaml)
./modlink

# Use specific config file
./modlink -config=myconfig.yaml

# Use config file with command line overrides
./modlink -config=myconfig.yaml -tcp-ip=10.0.0.50 -poll-interval=10s
```

### Command Line Configuration

#### Basic Example

```bash
# Bridge registers 100-102 from TCP device to RTU registers 0-2
./modlink \
  -tcp-ip=192.168.1.100 \
  -tcp-registers=100,101,102 \
  -targets=0,1,2 \
  -rtu-port=/dev/ttyUSB0
```

#### Advanced Example

```bash
# Poll every 10 seconds with higher baudrate and debug logging
./modlink \
  -tcp-ip=10.0.0.50 \
  -tcp-port=502 \
  -tcp-unit=1 \
  -tcp-registers=0,1,2,3,4,5 \
  -targets=10,11,12,13,14,15 \
  -poll-interval=10s \
  -rtu-port=/dev/ttyRS485 \
  -rtu-baudrate=19200 \
  -rtu-parity=E \
  -rtu-unit=5 \
  -store-size=2000 \
  -log-level=debug
```

#### Test Mode Example

```bash
# Test mode: generate random values (1-99) in first 10 registers without TCP
./modlink \
  -test-targets=10 \
  -rtu-port=/dev/ttyUSB0 \
  -log-level=debug

# Test with custom baudrate and more registers
./modlink \
  -test-targets=50 \
  -rtu-port=/dev/ttyS0 \
  -rtu-baudrate=115200 \
  -log-level=info
```

#### Help and Version Information

```bash
# Show detailed help with all options
./modlink -h

# Show version information
./modlink -version
```

## Configuration Options

### Configuration File

| Parameter | Description | Default | Example |
|-----------|-------------|---------|---------|
| `-config` | Path to YAML configuration file | `modlink.yaml` | `myconfig.yaml` |

### TCP Configuration (Remote Device Polling)

| Parameter | Description | Default | Example |
|-----------|-------------|---------|---------|
| `-tcp-ip` | IP address of the Modbus TCP device | Required | `192.168.1.100` |
| `-tcp-port` | TCP port of the Modbus device | `502` | `502` |
| `-tcp-unit` | Modbus unit ID for TCP requests (1-247) | `1` | `1` |
| `-tcp-registers` | Comma-separated list of holding register addresses | Required | `100,101,102` |
| `-poll-interval` | How often to poll the TCP device | `5s` | `10s`, `1m`, `30s` |

### RTU Configuration (Local Serial Server)

| Parameter | Description | Default | Example |
|-----------|-------------|---------|---------|
| `-rtu-port` | Serial port device path | Required | `/dev/ttyUSB0`, `COM1` |
| `-rtu-baudrate` | Serial communication speed | `9600` | `9600`, `19200`, `38400`, `115200` |
| `-rtu-parity` | Serial parity setting | `N` | `N` (None), `E` (Even), `O` (Odd) |
| `-rtu-stopbits` | Number of stop bits | `1` | `1`, `2` |
| `-rtu-unit` | Modbus unit ID for RTU server (1-247) | `1` | `1` |

### Server Configuration (General Settings)

| Parameter | Description | Default | Example |
|-----------|-------------|---------|---------|
| `-targets` | Target register addresses for TCP data | Required* | `0,1,2,3` |
| `-store-size` | Total number of registers in internal store | `1000` | `2000` |
| `-log-level` | Logging verbosity level | `info` | `debug`, `info`, `warn`, `error` |
| `-test-targets` | Enable test mode: generate random values (1-99) in N registers | `0` (disabled) | `10`, `20`, `50` |

*Not required when using test mode (`-test-targets`)

### Other Options

| Parameter | Description | Example |
|-----------|-------------|---------|
| `-version` | Show version information and exit | `./modlink -version` |
| `-h` | Show help information | `./modlink -h` |

## Architecture

### Components

1. **TCP Client** (`internal/tcp/`): Handles Modbus TCP communication with the remote device
2. **RTU Server** (`internal/rtu/`): Implements Modbus RTU protocol over serial interface
3. **Poller** (`internal/poller/`): Manages periodic TCP polling and register data transfer
4. **Store** (`internal/store/`): Thread-safe register storage with interface-based design
5. **Config** (`internal/config/`): Comprehensive configuration parsing and validation with YAML support
6. **Logger** (`internal/logger/`): Structured logging setup using Go's slog package
7. **Version** (`version/`): Build-time version information and reporting

### Data Flow

```text
TCP Device → TCP Client → Poller → Register Store → RTU Server → Serial Port → RTU Client
```

1. **Poller** periodically reads holding registers from the TCP device
2. **Register Store** maintains the current values in memory (thread-safe)
3. **RTU Server** responds to serial requests using stored data
4. **Logger** provides structured logging throughout the application
5. **Test Data** is automatically initialized in target registers for verification

### Register Mapping

The bridge performs 1:1 mapping between TCP holding registers and RTU input/holding registers:

```text
TCP Device (Remote)          modlink Bridge          RTU Client (Local)
┌─────────────────┐         ┌─────────────────┐     ┌─────────────────┐
│ Holding Regs    │  TCP    │ Internal Store  │ RTU │ Input/Holding   │
│                 │ ──────→ │                 │ ──→ │ Registers       │
│ Reg 100: 1234   │ Poll    │ Store[0]: 1234  │ FC  │ Reg 0: 1234     │
│ Reg 101: 5678   │ 5s      │ Store[1]: 5678  │ 03  │ Reg 1: 5678     │
│ Reg 102: 9012   │         │ Store[2]: 9012  │ 04  │ Reg 2: 9012     │
│ ...             │         │ ...             │     │ ...             │
└─────────────────┘         └─────────────────┘     └─────────────────┘

Configuration Example:
tcp_registers: [100, 101, 102]  ──┐
                                  ├── 1:1 mapping
targets:       [0,   1,   2  ]  ──┘

Function Codes:
• FC 03 (Read Holding Registers) → Returns same data as input registers
• FC 04 (Read Input Registers)   → Returns mapped TCP data
```

Key Points:

- TCP holding registers are mapped 1:1 to RTU input registers (function code 04)
- RTU holding registers (function code 03) serve the same data as input registers
- Register addresses are zero-based internally but follow Modbus addressing conventions
- The number of TCP registers must equal the number of target registers

### Dependencies

- **github.com/goburrow/modbus**: Modbus protocol implementation
- **go.bug.st/serial**: Cross-platform serial port communication
- **gopkg.in/yaml.v3**: YAML configuration parsing
- **Go 1.25**: Standard library features including slog

## Deployment

### Production Deployment

For production environments, use the provided systemd service configuration:

```bash
# Copy binary to system location
sudo cp modlink /usr/bin/modlink

# Copy and configure service file
sudo cp deploy/modlink.service /usr/lib/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable modlink
sudo systemctl start modlink
```

See the [deployment guide](deploy/README.md) for detailed instructions.

## Error Handling

- **Configuration Validation**: Comprehensive validation at startup with clear error messages
- **TCP Connection Issues**: Graceful handling of connection failures and timeouts
- **Serial Port Errors**: Proper handling of serial communication errors and disconnections
- **Invalid Requests**: Proper Modbus exception responses according to protocol standards
- **Graceful Shutdown**: Context-based cancellation with configurable timeout (10 seconds)
- **Resource Cleanup**: Proper cleanup of connections and resources on shutdown

## Logging

The application uses structured logging with configurable levels using Go's slog package:

```bash
# Debug level - verbose output for troubleshooting
./modlink -log-level=debug ...

# Info level - operational messages (default)
./modlink -log-level=info ...

# Warn level - warnings and errors only
./modlink -log-level=warn ...

# Error level - errors only
./modlink -log-level=error ...
```

### Log Output Examples

```text
2024/08/30 16:23:45 INFO Starting RTU Modbus Bridge tcp_ip=192.168.1.100 tcp_port=502 rtu_port=/dev/ttyUSB0 rtu_baudrate=9600 poll_interval=5s
2024/08/30 16:23:45 INFO Initialized register store size=1000
2024/08/30 16:23:45 INFO Initialized test data in registers targets=[0,1,2] count=3
2024/08/30 16:23:45 INFO Starting RTU server on port=/dev/ttyUSB0
2024/08/30 16:23:45 INFO Starting TCP poller interval=5s
2024/08/30 16:23:45 INFO RTU Modbus Bridge started successfully
```

## Troubleshooting

### Common Issues

1. **Serial Port Permission Denied**

   ```bash
   sudo chmod 666 /dev/ttyUSB0
   # Or add user to dialout group
   sudo usermod -a -G dialout $USER
   ```

2. **TCP Connection Refused**
   - Verify the TCP device IP address and port
   - Check network connectivity: `ping 192.168.1.100`
   - Ensure the Modbus TCP service is running on the device

3. **Configuration Validation Errors**
   - Ensure TCP registers and targets lists have same length
   - Verify register addresses are within valid range (0-65535)
   - Check Modbus unit IDs are between 1-247

4. **RTU Communication Issues**
   - Verify serial port settings match the RTU client
   - Check cable wiring and termination
   - Use debug logging to inspect communication

### Debug Mode

Enable debug logging for detailed troubleshooting:

```bash
./modlink -log-level=debug -tcp-ip=192.168.1.100 -tcp-registers=100 -targets=0 -rtu-port=/dev/ttyUSB0
```

This will show:

- Configuration loading and validation details
- TCP polling operations and responses
- Register store operations
- RTU server activity
- Test data initialization

### Testing with Example Configuration

Use the provided example configuration:

```bash
# Copy and modify the example
cp modlink.example.yaml modlink.yaml
# Edit modlink.yaml with your settings
./modlink
```

## Development

### Project Structure

```text
modlink/
├── main.go                    # Application entry point
├── go.mod                     # Go module definition
├── go.sum                     # Go module dependencies
├── Makefile                   # Build automation
├── modlink.example.yaml       # Example configuration file
├── .gitlab-ci.yml             # GitLab CI/CD pipeline
├── bin/                       # Compiled binaries (created by build)
├── coverage/                  # Test coverage reports
├── deploy/                    # Deployment configurations
│   ├── modlink.service        # Systemd service file
│   └── README.md              # Deployment guide
├── internal/
│   ├── config/               # Configuration parsing and validation
│   ├── logger/               # Structured logging setup
│   ├── tcp/                  # Modbus TCP client implementation
│   ├── rtu/                  # Modbus RTU server implementation
│   ├── poller/               # TCP polling logic
│   └── store/                # Register storage
├── version/                  # Version information
└── tmp/                      # Development files and examples
```

### Building and Testing

```bash
# Development build with debug symbols
make dev

# Run tests
make test

# Run tests with coverage
make test-coverage

# View coverage report in browser
open coverage/coverage.html

# Build release binaries for all platforms
make release

# Create distribution archives
make archive

# Clean build artifacts
make clean
```

### External Dependencies

The project uses minimal external dependencies:

- `github.com/goburrow/modbus`: Modbus protocol implementation
- `go.bug.st/serial`: Cross-platform serial port communication
- `gopkg.in/yaml.v3`: YAML configuration file parsing

### Build Configuration

Version information is embedded during build using ldflags:

```bash
# Manual build with version info
go build -ldflags="-X 'gitlab.nnz-ipc.net/pub/modlink/version.version=v1.0.0' \
                   -X 'gitlab.nnz-ipc.net/pub/modlink/version.commit=$(git rev-parse --short HEAD)' \
                   -X 'gitlab.nnz-ipc.net/pub/modlink/version.date=$(date -u +%Y-%m-%dT%H:%M:%SZ)'" \
         -o modlink .
```

### CI/CD Pipeline

The project includes a GitLab CI/CD pipeline (`.gitlab-ci.yml`) that:

- Runs tests with coverage reporting
- Builds binaries for multiple platforms
- Creates distribution archives
- Generates test coverage reports (HTML, XML, JUnit)
- Stores artifacts for download

## Repository Information

- **Module Path**: `gitlab.nnz-ipc.net/pub/modlink`
- **License**: See [LICENSE](LICENSE) file
- **Current Version**: Check latest git tags or run `./modlink -version`
