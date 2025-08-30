# RTU Modbus Bridge Deployment Guide

This guide provides instructions for deploying the RTU Modbus Bridge (modlink) as a system service on Linux systems using systemd.

## Prerequisites

- Linux system with systemd support
- Appropriate permissions to install system services
- Serial port access for RTU communication
- Network access to Modbus TCP devices

## Installation Steps

### 1. Binary Installation

Copy the compiled binary to the system directory:

```bash
# Copy the binary to /usr/bin
sudo cp modlink /usr/bin/modlink

# Make it executable
sudo chmod +x /usr/bin/modlink
```

### 2. Configuration File Setup

Create the configuration directory and copy the configuration file:

```bash
# Create configuration directory
sudo mkdir -p /etc

# Copy and customize the configuration file
sudo cp modlink.example.yaml /etc/modlink.yaml

# Edit the configuration file according to your needs
sudo nano /etc/modlink.yaml
```

**Important configuration parameters to customize:**

- `tcp.remote_ip`: IP address of your Modbus TCP device
- `tcp.remote_port`: Port of your Modbus TCP device (typically 502)
- `tcp.registers`: List of holding registers to poll from TCP device
- `rtu.port`: Serial port device path (e.g., `/dev/ttyUSB0`)
- `rtu.baudrate`: Serial communication speed
- `server.targets`: Target register addresses for RTU mapping

### 3. Service Installation

Install the systemd service:

```bash
# Copy the service file to systemd directory
sudo cp modlink.service /usr/lib/systemd/system/modlink.service

# Reload systemd daemon to recognize the new service
sudo systemctl daemon-reload
```

### 4. User Configuration

#### ⚠️ Important: Review and modify the service user if necessary

The service is configured to run as `root` user by default, which provides access to serial ports and system resources. However, for enhanced security, you may want to:

1. **Create a dedicated user** (recommended for production):

   ```bash
   # Create modlink user
   sudo useradd -r -s /bin/false modlink

   # Add user to dialout group for serial port access
   sudo usermod -a -G dialout,uucp modlink
   ```

2. **Modify the service file** to use the dedicated user:

   ```bash
   sudo nano /usr/lib/systemd/system/modlink.service
   ```

   Change these lines:

   ```ini
   User=modlink
   Group=modlink
   ```

3. **Ensure proper permissions**:

   ```bash
   # Make sure the user can read the config file
   sudo chown root:modlink /etc/modlink.yaml
   sudo chmod 640 /etc/modlink.yaml
   ```

### 5. Service Management

Enable and start the service:

```bash
# Enable the service to start automatically on boot
sudo systemctl enable modlink

# Start the service immediately
sudo systemctl start modlink

# Check service status
sudo systemctl status modlink
```

## Service Management Commands

### Basic Operations

```bash
# Start the service
sudo systemctl start modlink

# Stop the service
sudo systemctl stop modlink

# Restart the service
sudo systemctl restart modlink

# Check service status
sudo systemctl status modlink

# Enable auto-start on boot
sudo systemctl enable modlink

# Disable auto-start on boot
sudo systemctl disable modlink
```

### Monitoring and Troubleshooting

```bash
# View service logs
sudo journalctl -u modlink

# Follow logs in real-time
sudo journalctl -u modlink -f

# View recent logs with timestamps
sudo journalctl -u modlink --since "1 hour ago"

# Check if service is running
sudo systemctl is-active modlink

# Check if service is enabled
sudo systemctl is-enabled modlink
```

## Security Features

The service includes several security hardening features:

- **Resource Limits**: Memory limited to 20MB, file descriptors to 65536
- **Privilege Restrictions**: No new privileges, private tmp, protected system directories
- **Device Access**: Controlled access to serial devices via dialout/uucp groups
- **Logging**: All output directed to systemd journal with modlink identifier

## File Locations

- **Binary**: `/usr/bin/modlink`
- **Configuration**: `/etc/modlink.yaml`
- **Service File**: `/usr/lib/systemd/system/modlink.service`
- **Logs**: Available via `journalctl -u modlink`

## Troubleshooting

### Common Issues

1. **Service fails to start**:
   - Check configuration file syntax: `modlink --config=/etc/modlink.yaml`
   - Verify serial port permissions and availability
   - Check logs: `sudo journalctl -u modlink`

2. **Serial port access denied**:
   - Ensure user is in dialout/uucp groups
   - Verify serial port device exists and has correct permissions
   - Check for conflicting services using the same port

3. **TCP connection issues**:
   - Verify network connectivity to Modbus TCP device
   - Check firewall settings
   - Validate TCP device IP address and port in configuration

4. **Service stops unexpectedly**:
   - Review memory usage (service limited to 20MB)
   - Check for hardware issues with serial port
   - Monitor logs for error patterns

## Updates and Maintenance

To update the service:

1. Stop the service: `sudo systemctl stop modlink`
2. Replace the binary: `sudo cp new-modlink /usr/bin/modlink`
3. Update configuration if needed: `sudo nano /etc/modlink.yaml`
4. Restart the service: `sudo systemctl start modlink`

For configuration changes only:

```bash
sudo systemctl reload modlink
# or
sudo systemctl restart modlink
```
