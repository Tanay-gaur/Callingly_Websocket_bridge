# Usage Guide

## Installation

### Download Binary

Download the appropriate binary for your platform from the releases or build from source.

### Build from Source

```bash
git clone <repository-url>
cd livekit-websocket-bridge
./scripts/build.sh
```

## Configuration

### Environment Variables

You can use environment variables instead of command-line flags:

```bash
export LIVEKIT_HOST="wss://your-server.com"
export LIVEKIT_API_KEY="your-api-key"
export LIVEKIT_API_SECRET="your-api-secret"
export LIVEKIT_ROOM_NAME="your-room"
export LIVEKIT_IDENTITY="bridge-identity"
```

### Configuration File

Create a `config.json` file:

```json
{
  "host": "wss://your-server.com",
  "apiKey": "your-api-key",
  "apiSecret": "your-api-secret",
  "roomName": "your-room",
  "identity": "bridge-identity",
  "addr": ":8080"
}
```

## Web Client Usage

1. Start the bridge server
2. Open browser to `http://localhost:8080`
3. Grant microphone permissions
4. Speak into microphone
5. Audio will be transmitted to LiveKit room

## Integration Examples

### JavaScript Client

```javascript
const ws = new WebSocket('ws://localhost:8080/websocket');

navigator.mediaDevices.getUserMedia({ audio: true })
  .then(stream => {
    const mediaRecorder = new MediaRecorder(stream, {
      mimeType: 'audio/webm;codecs=opus'
    });
    
    mediaRecorder.ondataavailable = event => {
      if (event.data.size > 0) {
        ws.send(event.data);
      }
    };
    
    mediaRecorder.start(100); // 100ms chunks
  });
```

### LiveKit Room Connection

```javascript
// Connect to the same LiveKit room to hear the bridge audio
import { Room } from 'livekit-client';

const room = new Room();
await room.connect('wss://your-server.com', token);

room.on('trackSubscribed', (track, publication, participant) => {
  if (participant.identity === 'bridge-identity') {
    // This is audio from the WebSocket bridge
    const audioElement = track.attach();
    document.body.appendChild(audioElement);
  }
});
```

## Monitoring

### Health Check

```bash
curl http://localhost:8080/health
```

### Metrics

Monitor the following:
- WebSocket connections
- Audio packet processing rate
- LiveKit connection status
- Memory and CPU usage

## Security Considerations

- Use HTTPS/WSS in production
- Implement authentication for WebSocket connections
- Rotate LiveKit credentials regularly
- Monitor for unauthorized access

## Scaling

### Horizontal Scaling

- Deploy multiple bridge instances
- Use load balancer for WebSocket connections
- Each instance can handle multiple concurrent connections

### Vertical Scaling

- Increase server resources for higher concurrent connections
- Monitor memory usage for optimal performance

