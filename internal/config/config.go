package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"gopkg.in/yaml.v3"
)

type FileConfig struct {
	Regions []string `yaml:"regions"`
}

type ConfigManager struct {
	regions []string
}

func NewConfigManager() *ConfigManager {
	return &ConfigManager{}
}

func (c *ConfigManager) Load() ([]string, error) {
	if err := c.EnsureFile(); err != nil {
		return nil, err
	}

	envRegions, err := c.loadFromEnv()
	if err == nil && len(envRegions) > 0 {
		c.regions = c.normalizeRegions(envRegions)
		return c.regions, nil
	}

	fileRegions, err := c.loadFromFile()
	if err != nil {
		return nil, fmt.Errorf("failed to load config file: %w", err)
	}
	c.regions = c.normalizeRegions(fileRegions)
	if len(c.regions) > 0 {
		return c.regions, nil
	}

	cmdRegions, err := c.loadFromCommand()
	if err != nil {
		return nil, fmt.Errorf("failed to load command arguments: %w", err)
	}
	c.regions = c.normalizeRegions(cmdRegions)
	if len(c.regions) > 0 {
		return c.regions, nil
	}

	return []string{}, nil
}

func (c *ConfigManager) loadFromEnv() ([]string, error) {
	if env := os.Getenv("AWS_REGIONS"); env != "" {
		return c.ParseRegions(env)
	}

	if env := os.Getenv("AWS_EC2_REGIONS"); env != "" {
		return c.ParseRegions(env)
	}

	return nil, nil
}

func configDir() string {
	return filepath.Join(os.Getenv("HOME"), ".config", "aws-ec2")
}

func configFile() (string, error) {
	dir := configDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		ext := strings.ToLower(filepath.Ext(name))
		if ext == ".yaml" || ext == ".yml" {
			return filepath.Join(dir, name), nil
		}
	}
	return "", nil
}

func (c *ConfigManager) loadFromFile() ([]string, error) {
	path, err := configFile()
	if err != nil {
		return nil, err
	}
	if path == "" {
		return nil, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", path, err)
	}

	var fc FileConfig
	if err := yaml.Unmarshal(data, &fc); err != nil {
		return nil, fmt.Errorf("failed to parse config file %s: %w", path, err)
	}

	return fc.Regions, nil
}

func (c *ConfigManager) EnsureFile() error {
	dir := configDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	path, err := configFile()
	if err != nil {
		return err
	}
	if path != "" {
		return nil
	}

	path = filepath.Join(dir, "config.yaml")
	content := "regions:\n  - us-east-1\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("failed to create config file: %w", err)
	}
	return nil
}

func (c *ConfigManager) loadFromCommand() ([]string, error) {
	if env := os.Getenv("AWS_EC2_REGIONS_CLI"); env != "" {
		return c.ParseRegions(env)
	}

	return nil, nil
}

func (c *ConfigManager) ParseRegions(input string) ([]string, error) {
	input = strings.TrimSpace(input)

	if input == "" {
		return nil, errors.New("empty region list")
	}

	parts := strings.Split(input, ",")
	var regions []string

	for _, part := range parts {
		region := strings.TrimSpace(part)
		if region != "" {
			regions = append(regions, region)
		}
	}

	if len(regions) == 0 {
		return nil, errors.New("no valid regions found")
	}

	return regions, nil
}

func (c *ConfigManager) normalizeRegions(regions []string) []string {
	seen := make(map[string]bool)
	var uniqueRegions []string

	for _, region := range regions {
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

func (c *ConfigManager) GetRegions() []string {
	return c.regions
}

func (c *ConfigManager) HasRegions() bool {
	return len(c.regions) > 0
}

type Msg struct {
	tea.Msg
}

func NewMsg(msg tea.Msg) Msg {
	return Msg{msg}
}
