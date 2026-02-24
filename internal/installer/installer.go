package installer
package installer

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/joseph.lopes/strange/internal/config"
	"github.com/joseph.lopes/strange/internal/plugin"
)

// Installer handles installation of tools
type Installer struct {
	config        *config.Config
	pluginManager *plugin.Manager



































































}	return err == nil	_, err := os.Stat(installDir)	installDir := filepath.Join(i.config.DataDir, "installs", tool, version)func (i *Installer) IsInstalled(tool, version string) bool {// IsInstalled checks if a specific version is installed}	return nil	fmt.Printf("Successfully uninstalled %s@%s\n", tool, version)	}		return fmt.Errorf("failed to uninstall: %w", err)	if err := os.RemoveAll(installDir); err != nil {	}		return fmt.Errorf("version not installed: %s@%s", tool, version)	if _, err := os.Stat(installDir); os.IsNotExist(err) {		installDir := filepath.Join(i.config.DataDir, "installs", tool, version)func (i *Installer) Uninstall(tool, version string) error {// Uninstall removes a specific version of a tool}	return nil	fmt.Printf("Successfully installed %s@%s\n", tool, version)	}		return fmt.Errorf("failed to install: %w", err)	if err := p.Install(version, installDir); err != nil {	fmt.Printf("Installing %s@%s...\n", tool, version)	// Install	}		return fmt.Errorf("failed to download: %w", err)	if err := p.Download(version, downloadDir); err != nil {	fmt.Printf("Downloading %s@%s...\n", tool, version)	// Download	}		return fmt.Errorf("failed to create install directory: %w", err)	if err := os.MkdirAll(installDir, 0755); err != nil {	}		return fmt.Errorf("failed to create download directory: %w", err)	if err := os.MkdirAll(downloadDir, 0755); err != nil {	installDir := filepath.Join(i.config.DataDir, "installs", tool, version)	downloadDir := filepath.Join(i.config.DataDir, "downloads", tool)	// Create directories	}		return fmt.Errorf("plugin not found: %s", tool)	if !ok {	p, ok := i.pluginManager.Get(tool)func (i *Installer) Install(tool, version string) error {// Install installs a specific version of a tool}	}		pluginManager: pm,		config:        cfg,	return &Installer{func New(cfg *config.Config, pm *plugin.Manager) *Installer {// New creates a new installer}