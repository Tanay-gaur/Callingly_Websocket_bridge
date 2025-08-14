package pkg

import (
	"fmt"
	lksdk "github.com/livekit/server-sdk-go/v2"
	"github.com/pion/webrtc/v3"
)

var livekitRoom *lksdk.Room

func InitLiveKitConnection(host, apiKey, apiSecret, roomName, identity string) *lksdk.Room {
	// Check if existing connection is still valid
	if livekitRoom != nil {
		// Test if the connection is still active by checking LocalParticipant
		if livekitRoom.LocalParticipant != nil {
			fmt.Printf("Using existing LiveKit room connection\n")
			return livekitRoom
		} else {
			fmt.Printf("Existing LiveKit connection is invalid, reconnecting...\n")
			livekitRoom = nil
		}
	}
	
	fmt.Printf("Connecting to LiveKit room: %s\n", roomName)
	room, err := lksdk.ConnectToRoom(host, lksdk.ConnectInfo{
		APIKey:              apiKey,
		APISecret:           apiSecret,
		RoomName:            roomName,
		ParticipantIdentity: identity,
	}, &lksdk.RoomCallback{}, lksdk.WithAutoSubscribe(false))
	if err != nil {
		fmt.Printf("Error connecting to LiveKit room: %v\n", err)
		return nil
	}
	
	fmt.Printf("Successfully connected to LiveKit room\n")
	livekitRoom = room
	return livekitRoom
}

func PublishAudioTrack(host, apiKey, apiSecret, roomName, identity string) *lksdk.LocalTrack {
	room := InitLiveKitConnection(host, apiKey, apiSecret, roomName, identity)
	if room == nil {
		fmt.Printf("Failed to initialize LiveKit connection\n")
		return nil
	}
	
	publicationOptions := &lksdk.TrackPublicationOptions{
		Name: "microphone",
	}

	audioTrack, err := lksdk.NewLocalTrack(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeOpus})
	if err != nil {
		fmt.Printf("Error creating audio track: %v\n", err)
		return nil
	}

	if _, err = room.LocalParticipant.PublishTrack(audioTrack, publicationOptions); err != nil {
		fmt.Printf("Error publishing audio track: %v\n", err)
		
		// If publishing fails, try to reconnect and publish again
		fmt.Printf("Attempting to reconnect and retry publishing...\n")
		livekitRoom = nil // Force reconnection
		room = InitLiveKitConnection(host, apiKey, apiSecret, roomName, identity)
		if room != nil {
			if _, err = room.LocalParticipant.PublishTrack(audioTrack, publicationOptions); err != nil {
				fmt.Printf("Error publishing audio track after reconnection: %v\n", err)
				return nil
			} else {
				fmt.Printf("Audio track published successfully after reconnection\n")
				return audioTrack
			}
		}
		return nil
	}

	fmt.Printf("Audio track published successfully\n")
	return audioTrack
}


