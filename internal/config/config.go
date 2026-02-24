package config

import (
	"os"
	"path/filepath"
)

// Config holds the application configuration
type Config struct {
	// ConfigDir is the directory where Strange stores its configuration
	ConfigDir string
	// DataDir is the directory where Strange stores installed tools
	DataDir string
	// ShimDir is the directory where Strange stores shims
	ShimDir string
}

// DefaultConfig returns the default configuration
func DefaultConfig() (*Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	configDir := filepath.Join(homeDir, ".config", "strange")
	dataDir := filepath.Join(homeDir, ".local", "share", "strange")
	shimDir := filepath.Join(dataDir, "shims")

	return &Config{
		ConfigDir: configDir,
		DataDir:   dataDir,
		ShimDir:   shimDir,
	}, nil
}

// EnsureDirectories creates all necessary directories
func (c *Config) EnsureDirectories() error {
	dirs := []string{
		c.ConfigDir,
		c.DataDir,
		c.ShimDir,
		filepath.Join(c.DataDir, "installs"),
		filepath.Join(c.DataDir, "downloads"),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	return nil
}

// ToolVersionsFile returns the path to the local .tool-versions file
func ToolVersionsFile() string {
	pwd, _ := os.Getwd()
	return filepath.Join(pwd, ".tool-versions")
}

// GlobalConfigFile returns the path to the global config file
func (c *Config) GlobalConfigFile() string {
	return filepath.Join(c.ConfigDir, "config.toml")
}
