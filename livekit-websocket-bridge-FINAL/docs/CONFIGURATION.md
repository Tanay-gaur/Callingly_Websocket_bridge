# Configuration Guide

The LiveKit WebSocket Bridge supports configuration through JSON or YAML files, making it easy to manage different environments and deployment scenarios.

## Configuration File Formats

The bridge supports both JSON and YAML configuration formats:

- **JSON**: `config.json`, `config.example.json`
- **YAML**: `config.yaml`, `config.yml`, `config.example.yaml`

## Configuration Structure

### LiveKit Settings

```yaml
livekit:
  host: "wss://your-livekit-server.livekit.cloud"    # LiveKit server WebSocket URL
  api_key: "your-api-key-here"                       # LiveKit API key
  api_secret: "your-api-secret-here"                 # LiveKit API secret
  room_name: "websocket-bridge-room"                 # Room name to join
  identity: "websocket-bridge-participant"           # Participant identity
```

### WebSocket Server Settings

```yaml
websocket:
  port: 8080        # Port for the WebSocket server
  host: "0.0.0.0"   # Host address (0.0.0.0 for all interfaces)
```

### Audio Processing Settings

```yaml
audio:
  sample_rate: 48000      # Audio sample rate in Hz
  channels: 1             # Number of audio channels (1 = mono, 2 = stereo)
  frame_duration: "20ms"  # Audio frame duration
```

### Logging Settings

```yaml
logging:
  level: "info"    # Log level: debug, info, warn, error
  format: "text"   # Log format: text, json
```

## Usage Examples

### Using a Configuration File

```bash
# Using JSON configuration
./livekit-websocket-bridge --config config.json

# Using YAML configuration
./livekit-websocket-bridge --config config.yaml
```

### Command Line Override

You can override any configuration setting using command line flags:

```bash
# Override LiveKit settings
./livekit-websocket-bridge --config config.json \
  --host "wss://different-server.livekit.cloud" \
  --room-name "different-room"

# Override server settings
./livekit-websocket-bridge --config config.yaml \
  --addr ":9090"
```

### Environment-Specific Configurations

#### Development Configuration

```yaml
# config.dev.yaml
livekit:
  host: "wss://dev-server.livekit.cloud"
  api_key: "dev-api-key"
  api_secret: "dev-api-secret"
  room_name: "dev-room"
  identity: "websocket-bridge-dev"

websocket:
  port: 8080
  host: "127.0.0.1"  # Local development

logging:
  level: "debug"     # Verbose logging for development
  format: "text"
```

#### Production Configuration

```yaml
# config.prod.yaml
livekit:
  host: "wss://production-server.livekit.cloud"
  api_key: "${LIVEKIT_API_KEY}"      # Use environment variables
  api_secret: "${LIVEKIT_API_SECRET}"
  room_name: "production-room"
  identity: "websocket-bridge-prod"

websocket:
  port: 8080
  host: "0.0.0.0"    # Accept connections from all interfaces

logging:
  level: "warn"      # Less verbose logging for production
  format: "json"     # Structured logging for production
```

## Configuration Validation

The bridge validates all configuration settings on startup:

- **Required fields**: All LiveKit credentials and connection details
- **Port ranges**: WebSocket port must be between 1-65535
- **Log levels**: Must be one of: debug, info, warn, error
- **Log formats**: Must be one of: text, json
- **Audio settings**: Sample rate and channels must be positive integers

## Default Values

If no configuration file is provided, the bridge uses these defaults:

```yaml
livekit:
  host: "wss://localhost:7880"
  room_name: "default-room"
  identity: "websocket-bridge"

websocket:
  port: 8080
  host: "0.0.0.0"

audio:
  sample_rate: 48000
  channels: 1
  frame_duration: "20ms"

logging:
  level: "info"
  format: "text"
```

## Security Considerations

### Protecting Credentials

1. **Never commit credentials** to version control
2. **Use environment variables** for sensitive data in production
3. **Set appropriate file permissions** (600) for configuration files containing secrets

```bash
# Set secure permissions for config files
chmod 600 config.prod.json
```

### Environment Variables

For production deployments, use environment variables for sensitive data:

```bash
export LIVEKIT_API_KEY="your-actual-api-key"
export LIVEKIT_API_SECRET="your-actual-api-secret"

# Configuration file can reference these
{
  "livekit": {
    "api_key": "${LIVEKIT_API_KEY}",
    "api_secret": "${LIVEKIT_API_SECRET}"
  }
}
```

## Troubleshooting

### Configuration Errors

- **"failed to read config file"**: Check file path and permissions
- **"unsupported config file format"**: Use .json, .yaml, or .yml extension
- **"failed to parse config file"**: Check JSON/YAML syntax
- **"invalid configuration"**: Review validation error messages

### Common Issues

1. **Missing required fields**: Ensure all LiveKit credentials are provided
2. **Invalid port numbers**: Use ports between 1-65535
3. **Invalid log levels**: Use debug, info, warn, or error
4. **File permissions**: Ensure the application can read the config file

### Validation Example

```bash
# Test configuration validation
./livekit-websocket-bridge --config config.json --help

# The bridge will validate the config and show any errors before starting
```

