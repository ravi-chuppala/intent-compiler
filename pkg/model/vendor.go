package model

import "fmt"

// Vendor represents a DPU hardware vendor.
type Vendor string

const (
	VendorIntel    Vendor = "intel"
	VendorNvidia   Vendor = "nvidia"
	VendorAMD      Vendor = "amd"
	VendorBroadcom Vendor = "broadcom"
)

var AllVendors = []Vendor{VendorIntel, VendorNvidia, VendorAMD, VendorBroadcom}

func ParseVendor(s string) (Vendor, error) {
	switch s {
	case "intel":
		return VendorIntel, nil
	case "nvidia":
		return VendorNvidia, nil
	case "amd", "pensando":
		return VendorAMD, nil
	case "broadcom":
		return VendorBroadcom, nil
	default:
		return "", fmt.Errorf("unknown vendor: %q", s)
	}
}

func (v Vendor) String() string { return string(v) }

func (v Vendor) DisplayName() string {
	switch v {
	case VendorIntel:
		return "Intel IPU"
	case VendorNvidia:
		return "NVIDIA BlueField"
	case VendorAMD:
		return "AMD Pensando"
	case VendorBroadcom:
		return "Broadcom Thor"
	default:
		return string(v)
	}
}

func (v Vendor) SDKName() string {
	switch v {
	case VendorIntel:
		return "IPDK"
	case VendorNvidia:
		return "DOCA"
	case VendorAMD:
		return "PenSDK"
	case VendorBroadcom:
		return "TruFlow"
	default:
		return "unknown"
	}
}

// DPUDevice represents a discovered DPU device on a host.
type DPUDevice struct {
	ID       string `yaml:"id" json:"id"`
	Vendor   Vendor `yaml:"vendor" json:"vendor"`
	Model    string `yaml:"model" json:"model"`
	Host     string `yaml:"host" json:"host"`
	Address  string `yaml:"address" json:"address"`
	Firmware string `yaml:"firmware,omitempty" json:"firmware,omitempty"`
	PCIeAddr string `yaml:"pcie_addr,omitempty" json:"pcie_addr,omitempty"`
	Speed    string `yaml:"speed,omitempty" json:"speed,omitempty"`
	Status   string `yaml:"status,omitempty" json:"status,omitempty"`
}

// DeviceInfo is returned by bridge Discover calls.
type DeviceInfo struct {
	Device       DPUDevice
	ARMCores     int
	MaxSpeed     string
	PCIeGen      int
	Capabilities []FeatureID
}

// DeviceStatus represents the current operational state of a DPU.
type DeviceStatus struct {
	DeviceID    string
	Online      bool
	Healthy     bool
	ActivePhase Phase
	Offloads    []OffloadStatus
	Error       string
}

// OffloadStatus represents the status of a single offloaded feature.
type OffloadStatus struct {
	Feature FeatureID
	Active  bool
	Stats   map[string]uint64
	Error   string
}
