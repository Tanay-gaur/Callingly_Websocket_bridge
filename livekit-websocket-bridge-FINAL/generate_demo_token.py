#!/usr/bin/env python3
"""
LiveKit Demo Token Generator
Generates access tokens for the WebSocket Bridge demo
"""

import jwt
import time
import sys

# Configuration - Replace with your actual credentials
API_KEY = "APIuzufheniJUe4"
API_SECRET = "LnQwZhmpKKtauf6R7LluiUpFfNgdbd4lpq6Mtfj5f9KD"
ROOM_NAME = "websocket-bridge-room"
LIVEKIT_HOST = "wss://callinglytest-2md9nz2k.livekit.cloud"

def generate_token(participant_name="Demo User", participant_id="demo-user", duration_hours=1):
    """Generate a LiveKit access token"""
    
    # Token payload
    payload = {
        "name": participant_name,
        "video": {
            "roomJoin": True,
            "room": ROOM_NAME,
            "canPublish": True,
            "canSubscribe": True,
            "canPublishData": True
        },
        "sub": participant_id,
        "iss": API_KEY,
        "nbf": int(time.time()),
        "exp": int(time.time()) + (duration_hours * 3600)
    }
    
    # Generate token
    token = jwt.encode(payload, API_SECRET, algorithm="HS256")
    return token

def main():
    print("🎬 LiveKit WebSocket Bridge Demo Token Generator")
    print("=" * 50)
    
    # Check if credentials are configured
    if API_KEY == "your-api-key-here" or API_SECRET == "your-api-secret-here":
        print("❌ Please configure your LiveKit credentials in this script:")
        print("   - API_KEY")
        print("   - API_SECRET") 
        print("   - LIVEKIT_HOST")
        sys.exit(1)
    
    # Generate tokens for demo
    print(f"🏠 LiveKit Host: {LIVEKIT_HOST}")
    print(f"🏢 Room Name: {ROOM_NAME}")
    print()
    
    # Token for demo user (viewer)
    demo_token = generate_token("Demo User", "demo-user")
    print("👤 Demo User Token:")
    print(demo_token)
    print()
    
    # Token for bridge participant (already configured in bridge)
    bridge_token = generate_token("WebSocket Bridge", "websocket-bridge")
    print("🌉 Bridge Participant Token:")
    print(bridge_token)
    print()
    
    # Generate join URLs
    demo_url = f"https://meet.livekit.io/custom?liveKitUrl={LIVEKIT_HOST}&token={demo_token}"
    print("🔗 Demo User Join URL:")
    print(demo_url)
    print()
    
    print("📋 Demo Instructions:")
    print("1. Use the Demo User Join URL to open LiveKit Meet")
    print("2. Start the WebSocket Bridge with your configuration")
    print("3. Open http://localhost:8080 for the web client")
    print("4. Grant microphone permission and speak")
    print("5. You should see 'websocket-bridge' participant and hear audio!")

if __name__ == "__main__":
    main()

