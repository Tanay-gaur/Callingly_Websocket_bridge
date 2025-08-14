# 🚀 Quick Start Guide - LiveKit WebSocket Bridge

## 5-Minute Setup & Demo

### Step 1: Extract Package
```bash
tar -xzf livekit-websocket-bridge-1.1.0-tested.tar.gz
cd livekit-websocket-bridge
```

### Step 2: Configure Credentials
```bash
# Edit demo-config.json with your LiveKit credentials
nano demo-config.json
```

Replace these values:
- `"host"`: Your LiveKit server URL (e.g., `wss://your-project.livekit.cloud`)
- `"api_key"`: Your LiveKit API key
- `"api_secret"`: Your LiveKit API secret

### Step 3: Generate Access Token
```bash
# Edit the token generator with your credentials
nano generate_demo_token.py

# Generate tokens
python3 generate_demo_token.py
```

### Step 4: Start the Bridge
```bash
./livekit-websocket-bridge --config demo-config.json
```

### Step 5: Test the Demo
1. **Open LiveKit Meet** using the generated URL
2. **Open web client** at `http://localhost:8080`
3. **Grant microphone permission** in the web client
4. **Speak into your microphone**
5. **Listen for your voice** in LiveKit Meet from the "websocket-bridge" participant

## ✅ Success Indicators

- Bridge shows: `"LiveKit connection established successfully"`
- Web client connects and shows microphone activity
- LiveKit Meet shows "websocket-bridge" participant
- You hear your voice in real-time through LiveKit Meet

## 🔧 Troubleshooting

**Connection Failed?**
- Verify LiveKit credentials in `demo-config.json`
- Check your LiveKit server URL format

**No Audio?**
- Grant microphone permission in browser
- Check both participants are in the same room
- Verify audio settings in LiveKit Meet

**Port Conflict?**
```bash
./livekit-websocket-bridge --config demo-config.json --addr ":9090"
```

## 📚 Full Documentation

- **Complete Demo Script**: `DEMO_SCRIPT.md`
- **Configuration Guide**: `docs/CONFIGURATION.md`
- **Test Results**: `TEST_RESULTS.md`

