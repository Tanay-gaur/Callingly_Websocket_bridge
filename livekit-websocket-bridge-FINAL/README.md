# LiveKit WebSocket Bridge

A high-performance WebSocket to LiveKit bridge that enables real-time audio streaming from web browsers to LiveKit cloud infrastructure.

## Overview

The LiveKit WebSocket Bridge acts as a connection layer between WebSocket clients (web browsers) and LiveKit servers running in the cloud. It receives audio data via WebSocket connections and publishes it to LiveKit rooms for real-time communication.

### Key Features

- **Audio-only streaming** - Optimized for voice communication
- **Real-time processing** - Low-latency audio transmission
- **Opus codec support** - Efficient audio compression
- **WebM stream handling** - Direct browser audio capture
- **LiveKit integration** - Seamless cloud connectivity
- **Cross-platform** - Runs on Linux, Windows, and macOS

## Architecture

```
Browser (Microphone) 
    ↓ WebSocket (WebM/Opus)
WebSocket Bridge Server
    ↓ LiveKit SDK  
LiveKit Cloud Server
    ↓ WebRTC
Other Participants (Speakers)
```

## Quick Start

### Prerequisites

- Go 1.21 or higher
- LiveKit server credentials (API key, secret, server URL)

### Building

```bash
# Build for current platform
./scripts/build.sh

# Build for multiple platforms
./scripts/build-cross-platform.sh
```

### Configuration

The bridge supports both configuration files and command-line flags for flexible deployment.

#### Using Configuration Files

Create a configuration file in JSON or YAML format:

```bash
# Copy example configuration
cp config.example.json config.json

# Edit with your LiveKit credentials
{
  "livekit": {
    "host": "wss://your-livekit-server.livekit.cloud",
    "api_key": "your-api-key",
    "api_secret": "your-api-secret",
    "room_name": "your-room",
    "identity": "websocket-bridge"
  },
  "websocket": {
    "port": 8080,
    "host": "0.0.0.0"
  }
}

# Run with configuration file
./livekit-websocket-bridge --config config.json
```

#### Using Command Line Flags

```bash
./livekit-websocket-bridge \
  --host "wss://your-livekit-server.livekit.cloud" \
  --api-key "your-api-key" \
  --api-secret "your-api-secret" \
  --room-name "your-room" \
  --identity "websocket-bridge" \
  --addr ":8080"
```

#### Hybrid Approach

You can combine configuration files with command-line overrides:

```bash
# Use config file as base, override specific settings
./livekit-websocket-bridge --config config.json --room-name "different-room"
```

For detailed configuration options, see [Configuration Guide](docs/CONFIGURATION.md).

### Web Client

Open your browser to `http://localhost:8080` to access the web client interface.

## Command Line Options

| Flag | Description | Required |
|------|-------------|----------|
| `--config` | Path to configuration file (JSON or YAML) | No |
| `--host` | LiveKit server WebSocket URL (overrides config) | No* |
| `--api-key` | LiveKit API key (overrides config) | No* |
| `--api-secret` | LiveKit API secret (overrides config) | No* |
| `--room-name` | LiveKit room name to join (overrides config) | No* |
| `--identity` | Participant identity for the bridge (overrides config) | No* |
| `--addr` | HTTP server address (overrides config, default: ":8080") | No |

*Required if not specified in configuration file

## Configuration Files

The bridge supports both JSON and YAML configuration formats. See [Configuration Guide](docs/CONFIGURATION.md) for detailed information.

### Example Configuration Files

- `config.example.json` - Basic JSON configuration template
- `config.example.yaml` - Basic YAML configuration template  
- `config.production.json` - Production-ready configuration example

## Configuration Examples

### Development
```bash
./livekit-websocket-bridge \
  --host "ws://localhost:7880" \
  --api-key "devkey" \
  --api-secret "secret" \
  --room-name "test-room" \
  --identity "websocket-bridge"
```

### Production
```bash
./livekit-websocket-bridge \
  --host "wss://your-production-server.livekit.cloud" \
  --api-key "APIxxxxxxxxxxxxx" \
  --api-secret "your-production-secret" \
  --room-name "production-room" \
  --identity "bridge-prod-001"
```

## Project Structure

```
livekit-websocket-bridge/
├── cmd/
│   └── main.go                 # Application entry point
├── pkg/
│   ├── config.go              # Configuration management
│   ├── livekit.go             # LiveKit integration
│   └── ebml.go                # WebM/EBML processing
├── scripts/
│   ├── build.sh               # Single platform build
│   ├── build-cross-platform.sh # Multi-platform build
│   └── package.sh             # Distribution packaging
├── docs/
│   ├── USAGE.md               # Usage guide
│   └── CONFIGURATION.md       # Configuration guide
├── config.example.json        # Example JSON configuration
├── config.example.yaml        # Example YAML configuration
├── config.production.json     # Production configuration template
├── config.test.json          # Test configuration
├── config.test.yaml          # Test YAML configuration
├── index.html                 # Web client interface
├── README.md                  # This file
├── CHANGELOG.md               # Version history
└── go.mod                     # Go module definition
```

## Technical Details

### Audio Processing Pipeline

1. **WebSocket Connection** - Browser connects via WebSocket
2. **WebM Stream Reception** - Receives WebM audio stream from browser
3. **Opus Extraction** - Extracts Opus-encoded audio packets
4. **LiveKit Publishing** - Publishes audio to LiveKit room
5. **Real-time Distribution** - LiveKit distributes to other participants

### Supported Formats

- **Input**: WebM container with Opus audio codec
- **Output**: Opus audio packets to LiveKit
- **Sample Rate**: 48kHz (standard for Opus)
- **Channels**: Mono (optimized for voice)

## Deployment

### Systemd Service (Linux)

Create `/etc/systemd/system/livekit-bridge.service`:

```ini
[Unit]
Description=LiveKit WebSocket Bridge
After=network.target

[Service]
Type=simple
User=livekit
WorkingDirectory=/opt/livekit-bridge
ExecStart=/opt/livekit-bridge/livekit-websocket-bridge \
  --host "wss://your-server.com" \
  --api-key "your-key" \
  --api-secret "your-secret" \
  --room-name "bridge-room" \
  --identity "bridge-service"
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

### Docker Deployment

```dockerfile
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY livekit-websocket-bridge .
COPY index.html .
EXPOSE 8080
CMD ["./livekit-websocket-bridge"]
```

## Troubleshooting

### Common Issues

1. **Connection Failed**
   - Verify LiveKit server URL and credentials
   - Check network connectivity
   - Ensure room exists or can be created

2. **No Audio**
   - Check browser microphone permissions
   - Verify Opus codec support
   - Monitor server logs for errors

3. **High Latency**
   - Check network conditions
   - Verify server proximity
   - Monitor CPU usage

### Debug Mode

Enable verbose logging by checking server console output for detailed processing information.

## Performance

- **Memory Usage**: ~25MB binary size
- **CPU Usage**: Low (optimized for real-time processing)
- **Latency**: <100ms typical (network dependent)
- **Concurrent Connections**: Scales with available resources

## License

This project is provided as-is for integration with LiveKit infrastructure.

## Support

For technical support and integration assistance, please refer to the LiveKit documentation and community resources.

