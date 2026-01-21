package config

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"gitlab.nnz-ipc.net/pub/modlink/version"
	"gopkg.in/yaml.v3"
)

type Config struct {
	TCP    TCPConfig    `json:"tcp" yaml:"tcp"`
	RTU    RTUConfig    `json:"rtu" yaml:"rtu"`
	Server ServerConfig `json:"server" yaml:"server"`
}

// TCPConfig configures the client that polls remote Modbus TCP devices
type TCPConfig struct {
	RemoteIP     string `json:"remote_ip" yaml:"remote_ip"`
	RemotePort   int    `json:"remote_port" yaml:"remote_port"`
	UnitID       byte   `json:"unit_id" yaml:"unit_id"`
	Registers    []int  `json:"registers" yaml:"registers"`
	PollInterval string `json:"poll_interval" yaml:"poll_interval"`
}

// RTUConfig configures the serial server that responds to RTU requests
type RTUConfig struct {
	Port     string `json:"port" yaml:"port"`
	Baudrate int    `json:"baudrate" yaml:"baudrate"`
	Parity   string `json:"parity" yaml:"parity"`
	StopBits int    `json:"stop_bits" yaml:"stop_bits"`
	UnitID   byte   `json:"unit_id" yaml:"unit_id"`
}

type ServerConfig struct {
	// Targets maps TCP register data to these RTU register addresses
	Targets []int `json:"targets" yaml:"targets"`
	// StoreSize must accommodate the highest target register address
	StoreSize int    `json:"store_size" yaml:"store_size"`
	LogLevel  string `json:"log_level" yaml:"log_level"`
	// TestTargets enables test mode with N registers generating random values (1-99)
	TestTargets int `json:"test_targets" yaml:"test_targets"`
}

func LoadFromYAML(filename string) (*Config, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open config file %s: %w", filename, err)
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			// Avoid masking the primary error with a close error
			fmt.Fprintf(os.Stderr, "Warning: failed to close config file: %v\n", closeErr)
		}
	}()

	var cfg Config
	decoder := yaml.NewDecoder(file)
	if err := decoder.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("failed to decode YAML config: %w", err)
	}

	return &cfg, nil
}

func Parse() (*Config, error) {
	var (
		showVersion = flag.Bool("version", false, "Show version information and exit")

		configFile = flag.String("config", "modlink.yaml", "Path to YAML configuration file")

		tcpIP        = flag.String("tcp-ip", "", "IP address of the Modbus TCP device to poll")
		tcpPort      = flag.Int("tcp-port", 502, "TCP port of the Modbus TCP device")
		tcpUnit      = flag.Int("tcp-unit", 1, "Modbus unit ID for TCP requests (1-247)")
		tcpRegs      = flag.String("tcp-registers", "", "Comma-separated list of holding register addresses to read from TCP device")
		pollInterval = flag.String("poll-interval", "5s", "How often to poll TCP device (e.g., '5s', '1m', '30s')")

		rtuPort   = flag.String("rtu-port", "", "Serial port for RTU server (e.g., '/dev/ttyUSB0', 'COM1')")
		rtuBaud   = flag.Int("rtu-baudrate", 9600, "Serial baudrate (9600, 19200, 38400, 115200)")
		rtuParity = flag.String("rtu-parity", "N", "Serial parity: 'N' (None), 'E' (Even), 'O' (Odd)")
		rtuStop   = flag.Int("rtu-stopbits", 1, "Serial stop bits (1 or 2)")
		rtuUnit   = flag.Int("rtu-unit", 1, "Modbus unit ID for RTU server (1-247)")

		targets     = flag.String("targets", "", "Comma-separated list of input register addresses where TCP data will be stored")
		storeSize   = flag.Int("store-size", 1000, "Total number of registers in internal store")
		logLevel    = flag.String("log-level", "info", "Log level: 'debug', 'info', 'warn', 'error'")
		testTargets = flag.Int("test-targets", 0, "Enable test mode: generate random values (1-99) in first N registers (0 disables)")
	)

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "RTU Modbus Bridge (modlink) - Bridges Modbus TCP polling to RTU serial interface\n\n")
		fmt.Fprintf(os.Stderr, "USAGE:\n")
		fmt.Fprintf(os.Stderr, "  %s [OPTIONS]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "DESCRIPTION:\n")
		fmt.Fprintf(os.Stderr, "  This program polls holding registers from a Modbus TCP device and makes the data\n")
		fmt.Fprintf(os.Stderr, "  available via a Modbus RTU server on a serial interface. This allows legacy RTU\n")
		fmt.Fprintf(os.Stderr, "  devices to access data from modern TCP devices.\n\n")
		fmt.Fprintf(os.Stderr, "CONFIGURATION:\n")
		fmt.Fprintf(os.Stderr, "  The application supports configuration via YAML file and command line arguments.\n")
		fmt.Fprintf(os.Stderr, "  Command line arguments take priority over YAML configuration values.\n")
		fmt.Fprintf(os.Stderr, "  Default config file: modlink.yaml (use -config to specify different path)\n\n")
		fmt.Fprintf(os.Stderr, "TCP CONFIGURATION (Remote Device Polling):\n")
		fmt.Fprintf(os.Stderr, "  These options configure the TCP client that polls a remote Modbus device.\n\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nRTU CONFIGURATION (Local Serial Server):\n")
		fmt.Fprintf(os.Stderr, "  These options configure the RTU server that provides data over serial.\n\n")
		fmt.Fprintf(os.Stderr, "\nSERVER CONFIGURATION (General Settings):\n")
		fmt.Fprintf(os.Stderr, "  General application settings and data mapping configuration.\n\n")
		fmt.Fprintf(os.Stderr, "EXAMPLES:\n")
		fmt.Fprintf(os.Stderr, "  # Using command line arguments only\n")
		fmt.Fprintf(os.Stderr, "  %s -tcp-ip=192.168.1.100 -tcp-registers=100,101,102 -targets=0,1,2 -rtu-port=/dev/ttyUSB0\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  # Using YAML config file\n")
		fmt.Fprintf(os.Stderr, "  %s -config=myconfig.yaml\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  # Using YAML config with command line overrides\n")
		fmt.Fprintf(os.Stderr, "  %s -config=myconfig.yaml -tcp-ip=10.0.0.50 -poll-interval=10s\n\n", os.Args[0])
	}

	flag.Parse()

	if *showVersion {
		fmt.Println(version.Full())
		os.Exit(0)
	}

	var cfg *Config

	// Load YAML config first, then override with CLI flags
	if _, err := os.Stat(*configFile); err == nil {
		cfg, err = LoadFromYAML(*configFile)
		if err != nil {
			return nil, fmt.Errorf("failed to load config from %s: %w", *configFile, err)
		}
	} else {
		// Use sensible defaults when no config file exists
		cfg = &Config{
			TCP: TCPConfig{
				RemotePort:   502,
				UnitID:       1,
				PollInterval: "5s",
			},
			RTU: RTUConfig{
				Baudrate: 9600,
				Parity:   "N",
				StopBits: 1,
				UnitID:   1,
			},
			Server: ServerConfig{
				StoreSize: 1000,
				LogLevel:  "info",
			},
		}
	}

	// CLI flags take precedence over YAML configuration
	if *tcpIP != "" {
		cfg.TCP.RemoteIP = *tcpIP
	}
	if flag.Lookup("tcp-port").Value.String() != "502" {
		cfg.TCP.RemotePort = *tcpPort
	}
	if flag.Lookup("tcp-unit").Value.String() != "1" {
		cfg.TCP.UnitID = byte(*tcpUnit)
	}
	if *tcpRegs != "" {
		regs, err := parseCSVInts(*tcpRegs)
		if err != nil {
			return nil, fmt.Errorf("invalid TCP registers: %w", err)
		}
		cfg.TCP.Registers = regs
	}
	if flag.Lookup("poll-interval").Value.String() != "5s" {
		cfg.TCP.PollInterval = *pollInterval
	}

	if *rtuPort != "" {
		cfg.RTU.Port = *rtuPort
	}
	if flag.Lookup("rtu-baudrate").Value.String() != "9600" {
		cfg.RTU.Baudrate = *rtuBaud
	}
	if flag.Lookup("rtu-parity").Value.String() != "N" {
		cfg.RTU.Parity = *rtuParity
	}
	if flag.Lookup("rtu-stopbits").Value.String() != "1" {
		cfg.RTU.StopBits = *rtuStop
	}
	if flag.Lookup("rtu-unit").Value.String() != "1" {
		cfg.RTU.UnitID = byte(*rtuUnit)
	}

	if *targets != "" {
		targs, err := parseCSVInts(*targets)
		if err != nil {
			return nil, fmt.Errorf("invalid target registers: %w", err)
		}
		cfg.Server.Targets = targs
	}
	if flag.Lookup("store-size").Value.String() != "1000" {
		cfg.Server.StoreSize = *storeSize
	}
	if flag.Lookup("log-level").Value.String() != "info" {
		cfg.Server.LogLevel = *logLevel
	}
	if flag.Lookup("test-targets").Value.String() != "0" {
		cfg.Server.TestTargets = *testTargets
	}

	// Ensure required configuration is present
	// In test mode, TCP and targets configuration is optional
	if cfg.Server.TestTargets > 0 {
		if cfg.RTU.Port == "" {
			return nil, errors.New("RTU serial port is required (-rtu-port or config file)")
		}
		// Test mode requires no TCP configuration
	} else {
		if cfg.TCP.RemoteIP == "" {
			return nil, errors.New("TCP IP address is required (-tcp-ip or config file)")
		}
		if len(cfg.TCP.Registers) == 0 {
			return nil, errors.New("TCP registers list is required (-tcp-registers or config file)")
		}
		if len(cfg.Server.Targets) == 0 {
			return nil, errors.New("target registers list is required (-targets or config file)")
		}
		if cfg.RTU.Port == "" {
			return nil, errors.New("RTU serial port is required (-rtu-port or config file)")
		}
	}

	// TCP and target register lists must have same length for 1:1 mapping (skip in test mode)
	if cfg.Server.TestTargets == 0 && len(cfg.TCP.Registers) != len(cfg.Server.Targets) {
		return nil, fmt.Errorf("number of TCP registers (%d) must match number of targets (%d)", len(cfg.TCP.Registers), len(cfg.Server.Targets))
	}

	// Validate Modbus unit ID constraints
	if cfg.TCP.UnitID < 1 || cfg.TCP.UnitID > 247 {
		return nil, fmt.Errorf("invalid TCP unit ID: %d (must be 1-247)", cfg.TCP.UnitID)
	}
	if cfg.RTU.UnitID < 1 || cfg.RTU.UnitID > 247 {
		return nil, fmt.Errorf("invalid RTU unit ID: %d (must be 1-247)", cfg.RTU.UnitID)
	}

	// Normalize parity to uppercase for consistent comparison
	p := strings.ToUpper(strings.TrimSpace(cfg.RTU.Parity))
	if p != "N" && p != "E" && p != "O" {
		return nil, fmt.Errorf("invalid parity: %s (expected 'N', 'E', or 'O')", cfg.RTU.Parity)
	}
	cfg.RTU.Parity = p

	// Validate RS-485 serial constraints
	if cfg.RTU.StopBits != 1 && cfg.RTU.StopBits != 2 {
		return nil, fmt.Errorf("invalid stop bits: %d (expected 1 or 2)", cfg.RTU.StopBits)
	}

	levelUpper := strings.ToUpper(cfg.Server.LogLevel)
	if levelUpper != "DEBUG" && levelUpper != "INFO" && levelUpper != "WARN" && levelUpper != "ERROR" {
		return nil, fmt.Errorf("invalid log level: %s (expected 'debug', 'info', 'warn', or 'error')", cfg.Server.LogLevel)
	}
	cfg.Server.LogLevel = strings.ToLower(cfg.Server.LogLevel)

	return cfg, nil
}

func parseCSVInts(s string) ([]int, error) {
	if strings.TrimSpace(s) == "" {
		return nil, errors.New("empty list")
	}
	parts := strings.Split(s, ",")
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		var v int
		_, err := fmt.Sscanf(p, "%d", &v)
		if err != nil {
			return nil, fmt.Errorf("invalid int '%s'", p)
		}
		if v < 0 || v > 0xFFFF {
			return nil, fmt.Errorf("value out of 16-bit range: %d", v)
		}
		out = append(out, v)
	}
	return out, nil
}
