package pkg

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v2"
)

// Config represents the application configuration
type Config struct {
	// LiveKit server configuration
	LiveKit LiveKitConfig `json:"livekit" yaml:"livekit"`
	
	// WebSocket server configuration
	WebSocket WebSocketConfig `json:"websocket" yaml:"websocket"`
	
	// Audio processing configuration
	Audio AudioConfig `json:"audio" yaml:"audio"`
	
	// Logging configuration
	Logging LoggingConfig `json:"logging" yaml:"logging"`
}

// LiveKitConfig contains LiveKit server settings
type LiveKitConfig struct {
	Host      string `json:"host" yaml:"host"`
	APIKey    string `json:"api_key" yaml:"api_key"`
	APISecret string `json:"api_secret" yaml:"api_secret"`
	RoomName  string `json:"room_name" yaml:"room_name"`
	Identity  string `json:"identity" yaml:"identity"`
}

// WebSocketConfig contains WebSocket server settings
type WebSocketConfig struct {
	Port int    `json:"port" yaml:"port"`
	Host string `json:"host" yaml:"host"`
}

// AudioConfig contains audio processing settings
type AudioConfig struct {
	SampleRate   int    `json:"sample_rate" yaml:"sample_rate"`
	Channels     int    `json:"channels" yaml:"channels"`
	FrameDuration string `json:"frame_duration" yaml:"frame_duration"`
}

// LoggingConfig contains logging settings
type LoggingConfig struct {
	Level  string `json:"level" yaml:"level"`
	Format string `json:"format" yaml:"format"`
}

// DefaultConfig returns a configuration with default values
func DefaultConfig() *Config {
	return &Config{
		LiveKit: LiveKitConfig{
			Host:      "wss://localhost:7880",
			APIKey:    "",
			APISecret: "",
			RoomName:  "default-room",
			Identity:  "websocket-bridge",
		},
		WebSocket: WebSocketConfig{
			Port: 8080,
			Host: "0.0.0.0",
		},
		Audio: AudioConfig{
			SampleRate:    48000,
			Channels:      1,
			FrameDuration: "20ms",
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "text",
		},
	}
}

// LoadConfig loads configuration from a file
func LoadConfig(configPath string) (*Config, error) {
	// Start with default configuration
	config := DefaultConfig()
	
	// If no config path provided, return defaults
	if configPath == "" {
		return config, nil
	}
	
	// Read config file
	data, err := ioutil.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}
	
	// Determine file format based on extension
	ext := strings.ToLower(filepath.Ext(configPath))
	
	switch ext {
	case ".json":
		err = json.Unmarshal(data, config)
	case ".yaml", ".yml":
		err = yaml.Unmarshal(data, config)
	default:
		return nil, fmt.Errorf("unsupported config file format: %s (supported: .json, .yaml, .yml)", ext)
	}
	
	if err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}
	
	// Validate configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}
	
	return config, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	// Validate LiveKit configuration
	if c.LiveKit.Host == "" {
		return fmt.Errorf("livekit.host is required")
	}
	if c.LiveKit.APIKey == "" {
		return fmt.Errorf("livekit.api_key is required")
	}
	if c.LiveKit.APISecret == "" {
		return fmt.Errorf("livekit.api_secret is required")
	}
	if c.LiveKit.RoomName == "" {
		return fmt.Errorf("livekit.room_name is required")
	}
	if c.LiveKit.Identity == "" {
		return fmt.Errorf("livekit.identity is required")
	}
	
	// Validate WebSocket configuration
	if c.WebSocket.Port <= 0 || c.WebSocket.Port > 65535 {
		return fmt.Errorf("websocket.port must be between 1 and 65535")
	}
	if c.WebSocket.Host == "" {
		return fmt.Errorf("websocket.host is required")
	}
	
	// Validate Audio configuration
	if c.Audio.SampleRate <= 0 {
		return fmt.Errorf("audio.sample_rate must be positive")
	}
	if c.Audio.Channels <= 0 {
		return fmt.Errorf("audio.channels must be positive")
	}
	
	// Validate Logging configuration
	validLevels := []string{"debug", "info", "warn", "error"}
	levelValid := false
	for _, level := range validLevels {
		if c.Logging.Level == level {
			levelValid = true
			break
		}
	}
	if !levelValid {
		return fmt.Errorf("logging.level must be one of: %v", validLevels)
	}
	
	validFormats := []string{"text", "json"}
	formatValid := false
	for _, format := range validFormats {
		if c.Logging.Format == format {
			formatValid = true
			break
		}
	}
	if !formatValid {
		return fmt.Errorf("logging.format must be one of: %v", validFormats)
	}
	
	return nil
}

// SaveConfig saves configuration to a file
func (c *Config) SaveConfig(configPath string) error {
	var data []byte
	var err error
	
	// Determine file format based on extension
	ext := strings.ToLower(filepath.Ext(configPath))
	
	switch ext {
	case ".json":
		data, err = json.MarshalIndent(c, "", "  ")
	case ".yaml", ".yml":
		data, err = yaml.Marshal(c)
	default:
		return fmt.Errorf("unsupported config file format: %s (supported: .json, .yaml, .yml)", ext)
	}
	
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}
	
	err = ioutil.WriteFile(configPath, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}
	
	return nil
}

