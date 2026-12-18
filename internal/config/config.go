package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// ConfigManager handles loading regions from multiple sources.
type ConfigManager struct {
	regions []string
}

// NewConfigManager creates a new configuration manager.
func NewConfigManager() *ConfigManager {
	return &ConfigManager{}
}

// Load loads configuration from all sources in priority order:
// 1. Environment variables (highest priority)
// 2. Config file (~/.config/aws-ec2/config.yaml)
// 3. Command-line arguments (override)
// Returns an error if configuration fails to load.
func (c *ConfigManager) Load() ([]string, error) {
	// Step 1: Try environment variables first (highest priority)
	envRegions, err := c.loadFromEnv()
	if err == nil && len(envRegions) > 0 {
		c.regions = c.normalizeRegions(envRegions)
		return c.regions, nil
	}

	// Step 2: Try config file (medium priority)
	if envRegions == nil {
		fileRegions, err := c.loadFromFile()
		if err != nil {
			return nil, fmt.Errorf("failed to load config file: %w", err)
		}
		c.regions = c.normalizeRegions(fileRegions)
		if len(c.regions) > 0 {
			return c.regions, nil
		}
	}

	// Step 3: Try command-line arguments (lowest priority)
	if len(c.regions) == 0 {
		cmdRegions, err := c.loadFromCommand()
		if err != nil {
			return nil, fmt.Errorf("failed to load command arguments: %w", err)
		}
		c.regions = c.normalizeRegions(cmdRegions)
		if len(c.regions) > 0 {
			return c.regions, nil
		}
	}

	// No regions configured - return empty list (will use default in main)
	return []string{}, nil
}

// loadFromEnv loads regions from environment variables.
func (c *ConfigManager) loadFromEnv() ([]string, error) {
	// Try AWS_REGIONS first (standard format)
	if env := os.Getenv("AWS_REGIONS"); env != "" {
		return c.ParseRegions(env)
	}

	// Try AWS_EC2_REGIONS (project-specific format)
	if env := os.Getenv("AWS_EC2_REGIONS"); env != "" {
		return c.ParseRegions(env)
	}

	return nil, nil
}

// loadFromFile loads regions from the config file.
func (c *ConfigManager) loadFromFile() ([]string, error) {
	configPath := filepath.Join(os.Getenv("HOME"), ".config", "aws-ec2", "config.yaml")

	// Check if config directory exists
	if _, err := os.Stat(filepath.Dir(configPath)); os.IsNotExist(err) {
		return nil, fmt.Errorf("config directory not found: %s", filepath.Dir(configPath))
	}

	file, err := os.Open(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	var regions []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Parse YAML-style list entries
		if strings.HasPrefix(line, "- ") {
			region := strings.TrimPrefix(line, "- ")
			region = strings.TrimSpace(region)

			if region != "" {
				regions = append(regions, region)
			}
		} else if strings.Contains(line, ":") {
			// Parse key: value format like "regions: us-east-1, ap-northeast-1"
			parts := strings.SplitN(line, ": ", 2)
			if len(parts) == 2 {
				regionStr := strings.TrimSpace(strings.TrimPrefix(parts[1], "["))
				if regionStr != "" {
					regions = append(regions, strings.Split(regionStr, ",")...)
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	return regions, nil
}

// loadFromCommand loads regions from command-line arguments.
func (c *ConfigManager) loadFromCommand() ([]string, error) {
	// Check for --regions flag in environment (simulating CLI args)
	if env := os.Getenv("AWS_EC2_REGIONS_CLI"); env != "" {
		return c.ParseRegions(env)
	}

	return nil, nil
}

// ParseRegions parses a comma-separated string into []string.
// This method is exported for use by external packages like main.go.
func (c *ConfigManager) ParseRegions(input string) ([]string, error) {
	// Trim whitespace from input
	input = strings.TrimSpace(input)

	if input == "" {
		return nil, fmt.Errorf("empty region list")
	}

	// Split by comma and trim each element
	parts := strings.Split(input, ",")
	var regions []string

	for _, part := range parts {
		region := strings.TrimSpace(part)
		if region != "" {
			regions = append(regions, region)
		}
	}

	if len(regions) == 0 {
		return nil, fmt.Errorf("no valid regions found")
	}

	return regions, nil
}

// normalizeRegions deduplicates and validates the region list.
func (c *ConfigManager) normalizeRegions(regions []string) []string {
	seen := make(map[string]bool)
	var uniqueRegions []string

	for _, region := range regions {
		// Trim whitespace and normalize case
		normalized := strings.TrimSpace(strings.ToLower(region))

		if normalized == "" {
			continue
		}

		if !seen[normalized] {
			seen[normalized] = true
			uniqueRegions = append(uniqueRegions, normalized)
		}
	}

	return uniqueRegions
}

// GetRegions returns the loaded regions.
func (c *ConfigManager) GetRegions() []string {
	return c.regions
}

// HasRegions checks if any regions are configured.
func (c *ConfigManager) HasRegions() bool {
	return len(c.regions) > 0
}

// Msg is a message type for the TUI.
type Msg struct {
	tea.Msg
}

// NewMsg creates a new message wrapper.
func NewMsg(msg tea.Msg) Msg {
	return Msg{msg}
}
