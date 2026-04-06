package bridge

import "github.com/ravi/intent-compiler/pkg/model"

// Bridge defines the vendor-neutral interface that every DPU vendor bridge must implement.
// Each method maps to a category of offloadable function. The intent compiler calls these
// methods after mapping high-level intents to concrete configurations.
type Bridge interface {
	// Vendor returns the vendor this bridge handles.
	Vendor() model.Vendor

	// Discovery
	Discover() (*model.DeviceInfo, error)
	Capabilities() []model.FeatureID

	// Networking
	ConfigureOVSOffload(cfg OVSConfig) error
	ConfigureTunnel(cfg TunnelConfig) error
	ConfigureACL(rules []ACLRule) error
	ConfigureNAT(cfg NATConfig) error
	ConfigureQoS(cfg QoSConfig) error

	// Security
	ConfigureIPsec(cfg IPsecConfig) error
	ConfigureFirewall(rules []FirewallRule) error
	ConfigureMACsec(cfg MACsecConfig) error

	// Storage
	ConfigureNVMeoF(cfg NVMeoFConfig) error
	ConfigureVirtioBlk(cfg VirtioBlkConfig) error
	ConfigureCompression(cfg CompressionConfig) error

	// Virtualization
	ConfigureSRIOV(cfg SRIOVConfig) error

	// Telemetry
	ConfigureTelemetry(cfg TelemetryConfig) error

	// Lifecycle
	Status() (*model.DeviceStatus, error)
	Reset() error
}

// --- Configuration structs passed to bridge methods ---

type OVSConfig struct {
	BridgeName       string
	EnableConntrack  bool
	EnableNAT        bool
	Uplinks          []string
	RepresentorPorts []string
}

type TunnelConfig struct {
	Type     string // vxlan, gre, geneve
	VNI      uint32
	LocalIP  string
	RemoteIP string
	DstPort  uint16
}

type ACLRule struct {
	Priority  int
	Direction string
	SrcIP     string
	DstIP     string
	SrcPort   uint16
	DstPort   uint16
	Protocol  string
	Action    string
}

type NATConfig struct {
	Type       string // snat, dnat
	ExternalIP string
	InternalIP string
	PortRange  string
}

type QoSConfig struct {
	MaxRateMbps   uint64
	BurstSizeKB   uint64
	PriorityQueue int
	PerVM         bool
	VMID          string
}

type IPsecConfig struct {
	Mode      string // transport, tunnel
	Cipher    string // aes-gcm-128, aes-gcm-256
	LocalIP   string
	RemoteIP  string
	SPI       uint32
	KeyHex    string
	Direction string // inbound, outbound, both
}

type FirewallRule struct {
	Priority  int
	SrcIP     string
	DstIP     string
	SrcPort   uint16
	DstPort   uint16
	Protocol  string
	Action    string // allow, deny
	Stateful  bool
}

type MACsecConfig struct {
	Interface string
	CipherSuite string
	KeyHex      string
	Enabled     bool
}

type NVMeoFConfig struct {
	Transport  string // tcp, rdma
	TargetIP   string
	TargetPort uint16
	NQN        string
	Namespace  int
}

type VirtioBlkConfig struct {
	DeviceName string
	BackendType string // file, nvme, remote
	BackendPath string
	Queues      int
}

type CompressionConfig struct {
	Algorithm string // lz4, deflate, zstd
	Level     int
	Inline    bool
}

type SRIOVConfig struct {
	NumVFs     int
	TrustMode  bool
	SpoofCheck bool
}

type TelemetryConfig struct {
	SFlowEnabled     bool
	SFlowRate        uint32
	CollectorIP      string
	CollectorPort    uint16
	FlowCounters     bool
	PTPEnabled       bool
	ExportFormat     string // sflow, ipfix, netflow
}
