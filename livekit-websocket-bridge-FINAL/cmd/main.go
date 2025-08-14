package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"livekit-websocket-bridge/pkg"

	"github.com/at-wat/ebml-go"
	"github.com/pion/webrtc/v3/pkg/media"
	"golang.org/x/net/websocket"
)

var (
	configFile = flag.String("config", "", "path to configuration file (JSON or YAML)")

	// Command line flags for backward compatibility
	addr      = flag.String("addr", "", "http service address (overrides config)")
	host      = flag.String("host", "", "livekit server host (overrides config)")
	apiKey    = flag.String("api-key", "", "livekit api key (overrides config)")
	apiSecret = flag.String("api-secret", "", "livekit api secret (overrides config)")
	roomName  = flag.String("room-name", "", "room name (overrides config)")
	identity  = flag.String("identity", "", "participant identity (overrides config)")
)

// Global configuration
var config *pkg.Config

func websocketServer(ws *websocket.Conn) {
	log.Println("WebSocket connection established.")
	websocketBuff := make([]byte, 5*1000*1000)
	mkvBuff := []byte{}
	foundClusters := false

	// Send a welcome message to the client
	ws.Write([]byte("WebSocket connected successfully"))

	audioTrack := pkg.PublishAudioTrack(
		config.LiveKit.Host,
		config.LiveKit.APIKey,
		config.LiveKit.APISecret,
		config.LiveKit.RoomName,
		config.LiveKit.Identity,
	)
	if audioTrack == nil {
		log.Println("Failed to publish audio track, but keeping WebSocket connection open for testing.")
		// Don't close the connection immediately - let the client test the WebSocket
		ws.Write([]byte("LiveKit audio track publishing failed, but WebSocket is working"))
	} else {
		log.Println("Audio track published successfully")
		ws.Write([]byte("Audio track published successfully"))
	}

	var (
		block struct {
			Block ebml.Block `ebml:"SimpleBlock,stop"`
		}

		timestampOffset, lastAudioTimestamp int64
	)

	for {
		n, err := ws.Read(websocketBuff)
		if err != nil {
			if err == io.EOF {
				log.Println("WebSocket connection closed by client.")
			} else {
				log.Printf("Error reading from WebSocket: %v\n", err)
			}
			break
		}
		log.Printf("Received %d bytes from WebSocket. Raw data (first 50 bytes): %x\n", n, websocketBuff[:n])
		mkvBuff = append(mkvBuff, websocketBuff[:n]...)

		if !foundClusters {
			clusterIndex := bytes.Index(mkvBuff, pkg.ClusterId)
			if clusterIndex == -1 {
				log.Println("No cluster found yet.")
				continue
			}

			log.Printf("Found cluster at index %d. mkvBuff length before slicing: %d\n", clusterIndex, len(mkvBuff))
			mkvBuff = mkvBuff[clusterIndex:]
			log.Printf("mkvBuff length after slicing: %d. Data (first 50 bytes): %x\n", len(mkvBuff), mkvBuff)
			foundClusters = true
		}

		for {
			if len(mkvBuff) == 0 {
				log.Println("mkvBuff is empty, waiting for more data.")
				break
			}

			log.Printf("Attempting to read cluster header. mkvBuff length: %d. Data (first 50 bytes): %x\n", len(mkvBuff), mkvBuff)
			if tsOffset, amountRead, err := pkg.ReadClusterHeader(mkvBuff); err != nil {
				log.Printf("Error reading cluster header: %v\n", err)
				break
			} else if amountRead != -1 {
				mkvBuff = mkvBuff[amountRead:]
				timestampOffset = tsOffset
				log.Printf("Cluster header read. amountRead: %d, timestampOffset: %d. mkvBuff length after header: %d. Data (first 50 bytes): %x\n", amountRead, timestampOffset, len(mkvBuff), mkvBuff)
			}

			currentTimestamp := int64(block.Block.Timecode) + int64(timestampOffset)
			millisecondDiff := currentTimestamp - lastAudioTimestamp
			lastAudioTimestamp = currentTimestamp

			log.Printf("Attempting to unmarshal EBML. mkvBuff length: %d. Data (first 50 bytes): %x\n", len(mkvBuff), mkvBuff)
			if err = ebml.Unmarshal(bytes.NewReader(mkvBuff), &block); errors.Is(err, io.ErrUnexpectedEOF) {
				log.Println("EBML Unmarshal: Unexpected EOF, need more data.")
				break
			} else if err != nil && !errors.Is(err, ebml.ErrReadStopped) {
				log.Printf("Error unmarshaling EBML: %v\n", err)
				break
			} else if len(block.Block.Data) != 1 {
				log.Println("Unexpected Block Data Length")
				break
			}

			fmt.Printf("Received WebM block with TrackNumber: %d, Timecode: %d, Data Length: %d\n", block.Block.TrackNumber, block.Block.Timecode, len(block.Block.Data[0]))

			if block.Block.TrackNumber == 1 {
				if audioTrack == nil {
					log.Printf("Audio track is nil, skipping audio processing but continuing WebSocket connection\n")
					// Continue processing but skip audio publishing
					opusData := block.Block.Data[0]
					log.Printf("Received audio data (not publishing): %d bytes\n", len(opusData))
				} else {
					// Send original Opus data directly to the Opus track
					opusData := block.Block.Data[0]
					log.Printf("Sending Opus data directly to LiveKit track, data length: %d bytes\n", len(opusData))

					// Use a standard duration for Opus audio frames (typically 20ms)
					sampleDuration := time.Duration(20) * time.Millisecond
					if millisecondDiff > 0 {
						sampleDuration = time.Duration(millisecondDiff) * time.Millisecond
					}

					log.Printf("Writing Opus audio sample to LiveKit track, data length: %d bytes, duration: %v\n", len(opusData), sampleDuration)
					if err = audioTrack.WriteSample(media.Sample{Data: opusData, Duration: sampleDuration}, nil); err != nil {
						log.Printf("Error writing Opus audio sample: %v\n", err)
						break
					}
					log.Printf("Successfully wrote Opus audio sample to LiveKit track\n")
				}
			}

			lengthSize := pkg.VariableWidthUintSize(uint64(len(block.Block.Data[0])))
			mkvBuff = mkvBuff[lengthSize+5:]             // Remove Block Header
			mkvBuff = mkvBuff[len(block.Block.Data[0]):] // Remove Block Data
		}
	}
}

func main() {
	flag.Parse()

	var err error

	// Load configuration from file or use defaults
	config, err = pkg.LoadConfig(*configFile)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Override config with command line flags if provided
	if *addr != "" {
		// Parse address and port from --addr flag (e.g., ":8080" or "0.0.0.0:8080")
		if strings.HasPrefix(*addr, ":") {
			// Just port specified (e.g., ":8080")
			port := strings.TrimPrefix(*addr, ":")
			if p, err := strconv.Atoi(port); err == nil {
				config.WebSocket.Port = p
			}
		} else if strings.Contains(*addr, ":") {
			// Address and port specified (e.g., "0.0.0.0:8080")
			parts := strings.Split(*addr, ":")
			if len(parts) == 2 {
				config.WebSocket.Host = parts[0]
				if p, err := strconv.Atoi(parts[1]); err == nil {
					config.WebSocket.Port = p
				}
			}
		}
	}
	if *host != "" {
		config.LiveKit.Host = *host
	}
	if *apiKey != "" {
		config.LiveKit.APIKey = *apiKey
	}
	if *apiSecret != "" {
		config.LiveKit.APISecret = *apiSecret
	}
	if *roomName != "" {
		config.LiveKit.RoomName = *roomName
	}
	if *identity != "" {
		config.LiveKit.Identity = *identity
	}

	// Validate final configuration
	if err := config.Validate(); err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}

	// Print configuration summary
	fmt.Printf("Starting LiveKit WebSocket Bridge with configuration:\n")
	fmt.Printf("  LiveKit Host: %s\n", config.LiveKit.Host)
	fmt.Printf("  Room Name: %s\n", config.LiveKit.RoomName)
	fmt.Printf("  Identity: %s\n", config.LiveKit.Identity)
	fmt.Printf("  Server Address: %s:%d\n", config.WebSocket.Host, config.WebSocket.Port)

	// Initialize LiveKit connection at startup
	fmt.Printf("Initializing LiveKit connection...\n")
	if pkg.InitLiveKitConnection(
		config.LiveKit.Host,
		config.LiveKit.APIKey,
		config.LiveKit.APISecret,
		config.LiveKit.RoomName,
		config.LiveKit.Identity,
	) == nil {
		log.Fatal("Failed to connect to LiveKit room. Please check your credentials and room settings.")
	}
	fmt.Printf("LiveKit connection established successfully\n")

	http.Handle("/", http.FileServer(http.Dir(".")))
	http.Handle("/websocket", websocket.Handler(websocketServer))

	serverAddr := fmt.Sprintf("%s:%d", config.WebSocket.Host, config.WebSocket.Port)
	fmt.Printf("Open http://%s to access this demo\n", serverAddr)
	log.Fatal(http.ListenAndServe(serverAddr, nil))
}
