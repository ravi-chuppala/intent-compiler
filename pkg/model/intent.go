package model

import "fmt"

// IntentKind classifies the type of intent.
type IntentKind string

const (
	IntentNetworking     IntentKind = "NetworkingIntent"
	IntentSecurity       IntentKind = "SecurityIntent"
	IntentStorage        IntentKind = "StorageIntent"
	IntentVirtualization IntentKind = "VirtualizationIntent"
	IntentTelemetry      IntentKind = "TelemetryIntent"
)

// Intent is the top-level intent declaration parsed from YAML.
type Intent struct {
	Kind     IntentKind        `yaml:"kind" json:"kind"`
	Metadata IntentMetadata    `yaml:"metadata" json:"metadata"`
	Spec     IntentSpec        `yaml:"spec" json:"spec"`
}

type IntentMetadata struct {
	Name   string            `yaml:"name" json:"name"`
	Labels map[string]string `yaml:"labels,omitempty" json:"labels,omitempty"`
}

// IntentSpec holds the parameters for any intent type.
type IntentSpec struct {
	// Target selection
	Host     string `yaml:"host,omitempty" json:"host,omitempty"`
	DeviceID string `yaml:"device_id,omitempty" json:"device_id,omitempty"`
	Vendor   string `yaml:"vendor,omitempty" json:"vendor,omitempty"`
	Tenant   string `yaml:"tenant,omitempty" json:"tenant,omitempty"`

	// Action
	Action string `yaml:"action" json:"action"`

	// Networking
	Features []string      `yaml:"features,omitempty" json:"features,omitempty"`
	Tunnels  []TunnelSpec  `yaml:"tunnels,omitempty" json:"tunnels,omitempty"`
	ACLs     []ACLRuleSpec `yaml:"acls,omitempty" json:"acls,omitempty"`
	NAT      *NATSpec      `yaml:"nat,omitempty" json:"nat,omitempty"`
	QoS      *QoSSpec      `yaml:"qos,omitempty" json:"qos,omitempty"`

	// Security
	Scope    string `yaml:"scope,omitempty" json:"scope,omitempty"`
	Method   string `yaml:"method,omitempty" json:"method,omitempty"`
	Cipher   string `yaml:"cipher,omitempty" json:"cipher,omitempty"`

	// Storage
	NVMeoF      *NVMeoFSpec   `yaml:"nvmeof,omitempty" json:"nvmeof,omitempty"`
	Compression *CompressSpec `yaml:"compression,omitempty" json:"compression,omitempty"`

	// Telemetry
	Sampling *SamplingSpec `yaml:"sampling,omitempty" json:"sampling,omitempty"`
}

// TunnelSpec defines a tunnel configuration.
type TunnelSpec struct {
	Type    string `yaml:"type" json:"type"` // vxlan, gre, geneve
	VNI     uint32 `yaml:"vni,omitempty" json:"vni,omitempty"`
	LocalIP string `yaml:"local_ip" json:"local_ip"`
	RemoteIP string `yaml:"remote_ip" json:"remote_ip"`
	DstPort  uint16 `yaml:"dst_port,omitempty" json:"dst_port,omitempty"`
}

// ACLRuleSpec defines a single ACL rule.
type ACLRuleSpec struct {
	Priority  int    `yaml:"priority" json:"priority"`
	Direction string `yaml:"direction" json:"direction"` // ingress, egress
	SrcIP     string `yaml:"src_ip,omitempty" json:"src_ip,omitempty"`
	DstIP     string `yaml:"dst_ip,omitempty" json:"dst_ip,omitempty"`
	SrcPort   uint16 `yaml:"src_port,omitempty" json:"src_port,omitempty"`
	DstPort   uint16 `yaml:"dst_port,omitempty" json:"dst_port,omitempty"`
	Protocol  string `yaml:"protocol,omitempty" json:"protocol,omitempty"`
	Action    string `yaml:"action" json:"action"` // allow, deny
}

// NATSpec defines NAT configuration.
type NATSpec struct {
	Type       string `yaml:"type" json:"type"` // snat, dnat
	ExternalIP string `yaml:"external_ip" json:"external_ip"`
	InternalIP string `yaml:"internal_ip" json:"internal_ip"`
	PortRange  string `yaml:"port_range,omitempty" json:"port_range,omitempty"`
}

// QoSSpec defines QoS/rate limiting configuration.
type QoSSpec struct {
	MaxRateMbps   uint64 `yaml:"max_rate_mbps" json:"max_rate_mbps"`
	BurstSizeKB   uint64 `yaml:"burst_size_kb,omitempty" json:"burst_size_kb,omitempty"`
	PriorityQueue int    `yaml:"priority_queue,omitempty" json:"priority_queue,omitempty"`
}

// NVMeoFSpec defines NVMe-oF configuration.
type NVMeoFSpec struct {
	Transport string `yaml:"transport" json:"transport"` // tcp, rdma
	TargetIP  string `yaml:"target_ip" json:"target_ip"`
	TargetPort uint16 `yaml:"target_port,omitempty" json:"target_port,omitempty"`
	NQN       string `yaml:"nqn" json:"nqn"`
	Namespace int    `yaml:"namespace,omitempty" json:"namespace,omitempty"`
}

// CompressSpec defines compression configuration.
type CompressSpec struct {
	Algorithm string `yaml:"algorithm" json:"algorithm"` // lz4, deflate, zstd
	Level     int    `yaml:"level,omitempty" json:"level,omitempty"`
}

// SamplingSpec defines telemetry sampling configuration.
type SamplingSpec struct {
	Type string `yaml:"type" json:"type"` // sflow, ipfix
	Rate uint32 `yaml:"rate" json:"rate"`
	CollectorIP string `yaml:"collector_ip" json:"collector_ip"`
	CollectorPort uint16 `yaml:"collector_port" json:"collector_port"`
}

// Validate performs basic validation on an intent.
func (i *Intent) Validate() error {
	if i.Kind == "" {
		return fmt.Errorf("intent kind is required")
	}
	if i.Spec.Action == "" {
		return fmt.Errorf("intent spec.action is required")
	}
	switch i.Kind {
	case IntentNetworking, IntentSecurity, IntentStorage, IntentVirtualization, IntentTelemetry:
		// valid
	default:
		return fmt.Errorf("unknown intent kind: %q", i.Kind)
	}
	return nil
}
