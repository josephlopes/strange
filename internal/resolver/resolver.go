package resolver

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
	"github.com/joseph.lopes/strange/internal/config"
)

// StrangeConfig represents the .strange.toml file structure
type StrangeConfig struct {
	Versions map[string]string `toml:"versions"`
	Config   map[string]any    `toml:"config,omitempty"`
}

// Resolver resolves which version of a tool to use
type Resolver struct {
	config *config.Config
}

// New creates a new resolver
func New(cfg *config.Config) *Resolver {
	return &Resolver{
		config: cfg,
	}
}

// Resolve resolves the version for a tool
// It checks in order:
// 1. Local .strange.toml file (current directory and parents)
// 2. Global configuration
func (r *Resolver) Resolve(tool string) (string, error) {
	// Check local .strange.toml
	version, err := r.resolveFromLocal(tool)
	if err == nil && version != "" {
		return version, nil
	}

	// Check global config
	version, err = r.resolveFromGlobal(tool)
	if err == nil && version != "" {
		return version, nil
	}

	return "", fmt.Errorf("no version configured for %s", tool)
}

// resolveFromLocal searches for .strange.toml file
// in current directory and parent directories
func (r *Resolver) resolveFromLocal(tool string) (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	// Walk up the directory tree
	for {
		configPath := filepath.Join(dir, ".strange.toml")
		if _, err := os.Stat(configPath); err == nil {
			if version, err := r.readStrangeConfig(configPath, tool); err == nil {
				return version, nil
			}
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			// Reached root
			break
		}
		dir = parent
	}

	return "", fmt.Errorf("not found in .strange.toml")
}

// readStrangeConfig reads a specific tool version from .strange.toml file
func (r *Resolver) readStrangeConfig(path, tool string) (string, error) {
	var cfg StrangeConfig
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return "", err
	}

	if version, ok := cfg.Versions[tool]; ok && version != "" {
		return version, nil
	}

	return "", fmt.Errorf("tool %s not found in file", tool)
}

// resolveFromGlobal reads from global configuration
func (r *Resolver) resolveFromGlobal(tool string) (string, error) {
	globalPath := r.config.GlobalConfigFile()
	if _, err := os.Stat(globalPath); os.IsNotExist(err) {
		return "", fmt.Errorf("global config not found")
	}

	return r.readStrangeConfig(globalPath, tool)
}

// SetLocal sets the version in local .strange.toml file
func (r *Resolver) SetLocal(tool, version string) error {
	path := filepath.Join(".", ".strange.toml")

	// Read existing content
	var cfg StrangeConfig
	if _, err := os.Stat(path); err == nil {
		// File exists, read it
		if _, err := toml.DecodeFile(path, &cfg); err != nil {
			return fmt.Errorf("failed to read existing config: %w", err)
		}
	}

	// Initialize versions map if needed
	if cfg.Versions == nil {
		cfg.Versions = make(map[string]string)
	}

	// Set the version
	cfg.Versions[tool] = version

	// Write back
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create config file: %w", err)
	}
	defer f.Close()

	encoder := toml.NewEncoder(f)
	if err := encoder.Encode(cfg); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

// SetGlobal sets the version in global configuration
func (r *Resolver) SetGlobal(tool, version string) error {
	// Ensure config directory exists
	if err := r.config.EnsureDirectories(); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	path := r.config.GlobalConfigFile()

	// Read existing content
	var cfg StrangeConfig
	if _, err := os.Stat(path); err == nil {
		// File exists, read it
		if _, err := toml.DecodeFile(path, &cfg); err != nil {
			return fmt.Errorf("failed to read existing config: %w", err)
		}
	}

	// Initialize versions map if needed
	if cfg.Versions == nil {
		cfg.Versions = make(map[string]string)
	}

	// Set the version
	cfg.Versions[tool] = version

	// Write back
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create config file: %w", err)
	}
	defer f.Close()

	encoder := toml.NewEncoder(f)
	if err := encoder.Encode(cfg); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}
