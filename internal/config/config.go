package config

import (
	"fmt"
	"os"

	"github.com/ravi/intent-compiler/pkg/model"
	"gopkg.in/yaml.v3"
)

// Config is the top-level application configuration.
type Config struct {
	LogLevel string       `yaml:"log_level"`
	Phase    PhaseConfig  `yaml:"phase"`
	Devices  []model.DPUDevice `yaml:"devices"`
	Bridges  BridgesConfig `yaml:"bridges"`
}

type PhaseConfig struct {
	Current     int  `yaml:"current"`
	AutoPromote bool `yaml:"auto_promote"`
}

type BridgesConfig struct {
	Nvidia   NvidiaBridgeConfig   `yaml:"nvidia"`
	Intel    IntelBridgeConfig    `yaml:"intel"`
	AMD      AMDBridgeConfig      `yaml:"amd"`
	Broadcom BroadcomBridgeConfig `yaml:"broadcom"`
}

type NvidiaBridgeConfig struct {
	SDKPath  string `yaml:"sdk_path"`
	BFBImage string `yaml:"bfb_image"`
}

type IntelBridgeConfig struct {
	IPDKPath  string `yaml:"ipdk_path"`
	P4Program string `yaml:"p4_program"`
}

type AMDBridgeConfig struct {
	PSMEndpoint string `yaml:"psm_endpoint"`
}

type BroadcomBridgeConfig struct {
	SONiCEndpoint string `yaml:"sonic_endpoint"`
}

// Load reads configuration from a YAML file.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validating config: %w", err)
	}

	return &cfg, nil
}

// DefaultConfig returns a sensible default configuration.
func DefaultConfig() *Config {
	return &Config{
		LogLevel: "info",
		Phase: PhaseConfig{
			Current:     1,
			AutoPromote: false,
		},
	}
}

// Validate checks the configuration for correctness.
func (c *Config) Validate() error {
	if c.Phase.Current < 1 || c.Phase.Current > 4 {
		return fmt.Errorf("phase.current must be 1-4, got %d", c.Phase.Current)
	}

	for i, d := range c.Devices {
		if d.ID == "" {
			return fmt.Errorf("device[%d]: id is required", i)
		}
		if _, err := model.ParseVendor(string(d.Vendor)); err != nil {
			return fmt.Errorf("device[%d] %q: %w", i, d.ID, err)
		}
	}

	return nil
}

// FindDevice looks up a device by ID.
func (c *Config) FindDevice(id string) (*model.DPUDevice, error) {
	for _, d := range c.Devices {
		if d.ID == id {
			return &d, nil
		}
	}
	return nil, fmt.Errorf("device %q not found in config", id)
}

// FindDevicesByHost returns all devices on a given host.
func (c *Config) FindDevicesByHost(host string) []model.DPUDevice {
	var out []model.DPUDevice
	for _, d := range c.Devices {
		if d.Host == host {
			out = append(out, d)
		}
	}
	return out
}

// FindDevicesByVendor returns all devices from a given vendor.
func (c *Config) FindDevicesByVendor(vendor model.Vendor) []model.DPUDevice {
	var out []model.DPUDevice
	for _, d := range c.Devices {
		if d.Vendor == vendor {
			out = append(out, d)
		}
	}
	return out
}
