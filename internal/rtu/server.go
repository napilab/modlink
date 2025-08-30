package rtu

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/goburrow/modbus"
	"gitlab.nnz-ipc.net/pub/modlink/internal/config"
	"gitlab.nnz-ipc.net/pub/modlink/internal/store"
	"go.bug.st/serial"
)

type Server struct {
	config config.RTUConfig
	store  store.RegisterGetter
	logger *slog.Logger

	port       serial.Port
	rtuHandler *modbus.RTUClientHandler
}

func NewServer(config config.RTUConfig, store store.RegisterGetter, logger *slog.Logger) *Server {
	return &Server{
		config: config,
		store:  store,
		logger: logger,
	}
}

func (s *Server) Run(ctx context.Context) error {
	if err := s.initialize(); err != nil {
		return fmt.Errorf("failed to initialize RTU server: %w", err)
	}
	defer s.close()

	s.logger.Info("RTU server started",
		slog.String("port", s.config.Port),
		slog.Int("baudrate", s.config.Baudrate),
		slog.String("parity", s.config.Parity),
		slog.Int("stop_bits", s.config.StopBits),
		slog.Int("unit_id", int(s.config.UnitID)),
	)

	return s.serve(ctx)
}

func (s *Server) initialize() error {
	pm, err := s.parityMode()
	if err != nil {
		return fmt.Errorf("invalid parity configuration: %w", err)
	}

	mode := &serial.Mode{
		BaudRate: s.config.Baudrate,
		Parity:   pm,
		DataBits: 8,
		StopBits: s.stopBitsMode(),
	}

	port, err := serial.Open(s.config.Port, mode)
	if err != nil {
		return fmt.Errorf("failed to open serial port %s: %w", s.config.Port, err)
	}
	s.port = port

	// RTU handler provides frame encoding/decoding for the Modbus RTU protocol
	s.rtuHandler = modbus.NewRTUClientHandler("")
	s.rtuHandler.SlaveId = s.config.UnitID

	s.logger.Debug("RTU server initialized",
		slog.String("port", s.config.Port),
		slog.String("mode", fmt.Sprintf("%d 8%s%d", s.config.Baudrate, s.config.Parity, s.config.StopBits)),
	)

	return nil
}

func (s *Server) close() {
	if s.port != nil {
		if err := s.port.Close(); err != nil {
			s.logger.Error("Failed to close serial port", slog.String("error", err.Error()))
		}
	}
	if s.rtuHandler != nil {
		if err := s.rtuHandler.Close(); err != nil {
			s.logger.Error("Failed to close RTU handler", slog.String("error", err.Error()))
		}
	}
	s.logger.Debug("RTU server resources cleaned up")
}

func (s *Server) serve(ctx context.Context) error {
	buf := make([]byte, 256)

	for {
		select {
		case <-ctx.Done():
			s.logger.Info("RTU server stopping", slog.String("reason", ctx.Err().Error()))
			return ctx.Err()
		default:
		}

		// Timeout prevents indefinite blocking on read operations
		if err := s.port.SetReadTimeout(2 * time.Second); err != nil {
			s.logger.Error("Failed to set read timeout", slog.String("error", err.Error()))
			continue
		}

		n, err := s.port.Read(buf)
		if err != nil {
			// Timeouts are expected during normal operation when no requests arrive
			if netErr, ok := err.(interface{ Timeout() bool }); ok && netErr.Timeout() {
				continue
			}
			s.logger.Error("RTU read error", slog.String("error", err.Error()))
			continue
		}

		if n < 4 { // Modbus RTU requires minimum: address(1) + function(1) + CRC(2)
			s.logger.Debug("RTU frame too short", slog.Int("bytes", n))
			continue
		}

		frame := make([]byte, n)
		copy(frame, buf[:n])

		s.logger.Debug("RTU received frame", slog.String("frame", fmt.Sprintf("% X", frame)))

		// Ignore frames not addressed to this unit ID
		if frame[0] != s.config.UnitID {
			s.logger.Debug("RTU frame not for this unit",
				slog.Int("expected_unit", int(s.config.UnitID)),
				slog.Int("received_unit", int(frame[0])),
			)
			continue
		}

		s.processFrame(frame)
	}
}

func (s *Server) processFrame(frame []byte) {
	pdu, err := s.rtuHandler.Decode(frame)
	if err != nil {
		s.logger.Error("RTU decode error", slog.String("error", err.Error()))
		return
	}

	s.logger.Debug("RTU processing request",
		slog.String("function", fmt.Sprintf("0x%02X", pdu.FunctionCode)),
		slog.Int("data_length", len(pdu.Data)),
	)

	responsePDU := s.processRequest(pdu)
	if responsePDU != nil {
		s.sendResponse(responsePDU)
	}
}

func (s *Server) processRequest(pdu *modbus.ProtocolDataUnit) *modbus.ProtocolDataUnit {
	switch pdu.FunctionCode {
	case modbus.FuncCodeReadInputRegisters:
		return s.handleReadInputRegisters(pdu)
	case modbus.FuncCodeReadHoldingRegisters:
		// Both function codes serve the same data in this bridge implementation
		return s.handleReadHoldingRegisters(pdu)
	default:
		s.logger.Debug("Unsupported function code",
			slog.String("function", fmt.Sprintf("0x%02X", pdu.FunctionCode)),
		)
		return s.createExceptionResponse(pdu.FunctionCode, modbus.ExceptionCodeIllegalFunction)
	}
}

// handleReadInputRegisters implements function code 04 (Read Input Registers)
func (s *Server) handleReadInputRegisters(pdu *modbus.ProtocolDataUnit) *modbus.ProtocolDataUnit {
	if len(pdu.Data) < 4 { // start address (2) + quantity (2)
		s.logger.Error("FC04 request too short", slog.Int("data_length", len(pdu.Data)))
		return s.createExceptionResponse(pdu.FunctionCode, modbus.ExceptionCodeIllegalDataValue)
	}

	// Parse request data (big-endian)
	startAddr := uint16(pdu.Data[0])<<8 | uint16(pdu.Data[1])
	quantity := uint16(pdu.Data[2])<<8 | uint16(pdu.Data[3])

	s.logger.Debug("FC04 read input registers request",
		slog.Int("start_addr", int(startAddr)),
		slog.Int("quantity", int(quantity)),
	)

	// Modbus spec limits register quantity per request
	if quantity == 0 || quantity > 125 {
		s.logger.Error("FC04 invalid quantity", slog.Int("quantity", int(quantity)))
		return s.createExceptionResponse(pdu.FunctionCode, modbus.ExceptionCodeIllegalDataValue)
	}

	// Convert 1-based Modbus addressing to 0-based array indexing
	// This is a common source of off-by-one errors in Modbus implementations
	arrayAddr := int(startAddr) - 1
	if arrayAddr < 0 {
		arrayAddr = 0
	}

	vals, ok := s.store.GetRange(arrayAddr, int(quantity))
	if !ok {
		s.logger.Error("FC04 address out of range",
			slog.Int("start_addr", int(startAddr)),
			slog.Int("quantity", int(quantity)),
			slog.Int("array_addr", arrayAddr),
		)
		return s.createExceptionResponse(pdu.FunctionCode, modbus.ExceptionCodeIllegalDataAddress)
	}

	s.logger.Debug("FC04 response",
		slog.Int("values_count", len(vals)),
		slog.Any("values", vals),
	)

	// Response format: byte_count + register_values (each register = 2 bytes, big-endian)
	responseData := make([]byte, 1+2*len(vals))
	responseData[0] = byte(2 * len(vals))

	for i, val := range vals {
		responseData[1+i*2] = byte(val >> 8)     // High byte first (big-endian)
		responseData[1+i*2+1] = byte(val & 0xFF) // Low byte
	}

	return &modbus.ProtocolDataUnit{
		FunctionCode: pdu.FunctionCode,
		Data:         responseData,
	}
}

// handleReadHoldingRegisters implements Modbus function code 03
// Both function codes serve the same data in this bridge implementation
func (s *Server) handleReadHoldingRegisters(pdu *modbus.ProtocolDataUnit) *modbus.ProtocolDataUnit {
	if len(pdu.Data) < 4 { // start address (2) + quantity (2)
		s.logger.Error("FC03 request too short", slog.Int("data_length", len(pdu.Data)))
		return s.createExceptionResponse(pdu.FunctionCode, modbus.ExceptionCodeIllegalDataValue)
	}

	startAddr := uint16(pdu.Data[0])<<8 | uint16(pdu.Data[1])
	quantity := uint16(pdu.Data[2])<<8 | uint16(pdu.Data[3])

	s.logger.Debug("FC03 read holding registers request",
		slog.Int("start_addr", int(startAddr)),
		slog.Int("quantity", int(quantity)),
	)

	if quantity == 0 || quantity > 125 {
		s.logger.Error("FC03 invalid quantity", slog.Int("quantity", int(quantity)))
		return s.createExceptionResponse(pdu.FunctionCode, modbus.ExceptionCodeIllegalDataValue)
	}

	arrayAddr := int(startAddr) - 1
	if arrayAddr < 0 {
		arrayAddr = 0
	}

	vals, ok := s.store.GetRange(arrayAddr, int(quantity))
	if !ok {
		s.logger.Error("FC03 address out of range",
			slog.Int("start_addr", int(startAddr)),
			slog.Int("quantity", int(quantity)),
			slog.Int("array_addr", arrayAddr),
		)
		return s.createExceptionResponse(pdu.FunctionCode, modbus.ExceptionCodeIllegalDataAddress)
	}

	s.logger.Debug("FC03 response",
		slog.Int("values_count", len(vals)),
		slog.Any("values", vals),
	)

	responseData := make([]byte, 1+2*len(vals))
	responseData[0] = byte(2 * len(vals))

	for i, val := range vals {
		responseData[1+i*2] = byte(val >> 8)     // high byte
		responseData[1+i*2+1] = byte(val & 0xFF) // low byte
	}

	return &modbus.ProtocolDataUnit{
		FunctionCode: pdu.FunctionCode,
		Data:         responseData,
	}
}

func (s *Server) createExceptionResponse(functionCode byte, exceptionCode byte) *modbus.ProtocolDataUnit {
	s.logger.Debug("Creating exception response",
		slog.String("function", fmt.Sprintf("0x%02X", functionCode)),
		slog.String("exception", fmt.Sprintf("0x%02X", exceptionCode)),
	)

	return &modbus.ProtocolDataUnit{
		FunctionCode: functionCode | 0x80, // High bit indicates exception response
		Data:         []byte{exceptionCode},
	}
}

func (s *Server) sendResponse(pdu *modbus.ProtocolDataUnit) {
	frame, err := s.rtuHandler.Encode(pdu)
	if err != nil {
		s.logger.Error("RTU encode error", slog.String("error", err.Error()))
		return
	}

	// Ensure response uses the correct unit ID
	if len(frame) > 0 {
		frame[0] = s.config.UnitID
	}

	s.logger.Debug("RTU sending response", slog.String("frame", fmt.Sprintf("% X", frame)))

	_, err = s.port.Write(frame)
	if err != nil {
		s.logger.Error("RTU write error", slog.String("error", err.Error()))
	}
}

func (s *Server) parityMode() (serial.Parity, error) {
	switch s.config.Parity {
	case "N":
		return serial.NoParity, nil
	case "E":
		return serial.EvenParity, nil
	case "O":
		return serial.OddParity, nil
	default:
		return serial.NoParity, fmt.Errorf("invalid parity: %s", s.config.Parity)
	}
}

func (s *Server) stopBitsMode() serial.StopBits {
	switch s.config.StopBits {
	case 2:
		return serial.TwoStopBits
	default:
		return serial.OneStopBit
	}
}
