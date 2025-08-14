# Changelog

## v1.1.0 - Configuration File Support

### New Features
- ✅ **Configuration File Support** - JSON and YAML configuration files
- ✅ **Command Line Override** - CLI flags override config file values
- ✅ **Multiple Config Formats** - Support for .json, .yaml, and .yml files
- ✅ **Configuration Validation** - Comprehensive validation with clear error messages
- ✅ **Example Configurations** - Production-ready configuration templates
- ✅ **Enhanced Documentation** - Detailed configuration guide

### Configuration Features
- **Structured Configuration** - Organized sections for LiveKit, server, audio, and logging
- **Default Values** - Sensible defaults for all optional settings
- **Environment-Specific Configs** - Separate configs for development and production
- **Backward Compatibility** - All existing command-line flags still work

### Example Configuration Files
- `config.example.json` - Basic JSON configuration template
- `config.example.yaml` - Basic YAML configuration template
- `config.production.json` - Production-ready configuration

### Documentation Updates
- **Configuration Guide** - Comprehensive guide at `docs/CONFIGURATION.md`
- **Updated README** - Configuration examples and usage
- **Migration Guide** - How to migrate from command-line flags

### Technical Improvements
- **Better Error Handling** - Clear error messages for configuration issues
- **Address Parsing** - Improved handling of server address and port
- **Validation Logic** - Comprehensive configuration validation

### Breaking Changes
- None - Full backward compatibility maintained

## v1.0.0 - Initial Release

### Features
- ✅ WebSocket to LiveKit bridge functionality
- ✅ Audio-only streaming support
- ✅ Real-time Opus audio processing
- ✅ WebM stream handling
- ✅ LiveKit cloud integration
- ✅ Cross-platform binary support
- ✅ Web client interface
- ✅ Command-line configuration
- ✅ Comprehensive documentation

### Technical Specifications
- **Audio Codec**: Opus (48kHz, mono)
- **Container Format**: WebM
- **Transport**: WebSocket + LiveKit WebRTC
- **Platforms**: Linux (amd64/arm64), Windows (amd64), macOS (amd64/arm64)
- **Binary Size**: ~25MB
- **Go Version**: 1.21+

### Architecture
- Modular package structure (`cmd/`, `pkg/`)
- Exported functions for reusability
- Clean separation of concerns
- Error handling and reconnection logic

### Build System
- Single platform build script
- Cross-platform build script
- Automated binary generation
- Dependency management

### Documentation
- Comprehensive README
- Usage guide
- API documentation
- Deployment examples

### Known Limitations
- Audio-only (no video support)
- Single room per bridge instance
- Requires LiveKit server credentials

### Future Enhancements
- Multi-room support
- Video streaming capability
- Authentication middleware
- Metrics and monitoring


## [1.1.0] - 2025-01-08

### Added
- **Configuration file support** - JSON and YAML configuration files
- **Environment-specific configs** - Example configurations for development, production, and testing
- **Configuration validation** - Comprehensive validation of all configuration settings
- **Hybrid configuration** - Support for combining config files with command-line overrides
- **Configuration documentation** - Detailed configuration guide with examples

### Changed
- **Improved configuration management** - Centralized configuration structure
- **Enhanced command-line interface** - Better flag organization and help text
- **Updated documentation** - Comprehensive configuration examples and guides

### Technical
- Added `pkg/config.go` with full configuration management
- Added YAML dependency (`gopkg.in/yaml.v2`)
- Created example configuration files for different environments
- Added configuration validation and error handling
- Updated main application to use new configuration system


