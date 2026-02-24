package shim
package shim

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/joseph.lopes/strange/internal/config"
)

// Manager handles shim creation and management
type Manager struct {
	config *config.Config
}

// New creates a new shim manager
func New(cfg *config.Config) *Manager {
	return &Manager{
		config: cfg,
	}
}

// Create creates a shim for a binary
func (m *Manager) Create(binName string) error {
	shimPath := filepath.Join(m.config.ShimDir, binName)

	// Create shim script
	// This is a simple approach - a more sophisticated version would
	// be a compiled Go binary that resolves the correct version
	shimContent := fmt.Sprintf(`#!/bin/sh
# Strange shim for %s
exec strange exec %s "$@"
`, binName, binName)

	if err := os.WriteFile(shimPath, []byte(shimContent), 0755); err != nil {
		return fmt.Errorf("failed to create shim: %w", err)

























































}	return nil	}		}			return err		if err := m.Create(bin); err != nil {	for _, bin := range binaries {	// Create shims for all binaries	}		return fmt.Errorf("failed to create shim directory: %w", err)	if err := os.MkdirAll(m.config.ShimDir, 0755); err != nil {	// Create shim directory	}		return fmt.Errorf("failed to remove shims: %w", err)	if err := os.RemoveAll(m.config.ShimDir); err != nil && !os.IsNotExist(err) {	// Remove all existing shimsfunc (m *Manager) Regenerate(binaries []string) error {// Regenerate regenerates all shims based on installed tools}	return shims, nil	}		}			shims = append(shims, entry.Name())		if !entry.IsDir() {	for _, entry := range entries {	shims := make([]string, 0, len(entries))	}		return nil, err		}			return []string{}, nil		if os.IsNotExist(err) {	if err != nil {	entries, err := os.ReadDir(m.config.ShimDir)func (m *Manager) List() ([]string, error) {// List returns all existing shims}	return nil	}		return fmt.Errorf("failed to remove shim: %w", err)	if err := os.Remove(shimPath); err != nil && !os.IsNotExist(err) {		shimPath := filepath.Join(m.config.ShimDir, binName)func (m *Manager) Remove(binName string) error {// Remove removes a shim}	return nil	}