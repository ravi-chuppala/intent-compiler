package ir

import "fmt"

// ---------------------------------------------------------------------------
// IR Node Types
// ---------------------------------------------------------------------------

type NodeType string

const (
	NodeForwarding NodeType = "FORWARDING"
	NodeBridging   NodeType = "BRIDGING"
	NodeTunnel     NodeType = "TUNNEL"
	NodeVRF        NodeType = "VRF"
	NodeACL        NodeType = "ACL"
	NodeConnTrack  NodeType = "CONN_TRACK"
	NodeNAT        NodeType = "NAT"
	NodeCrypto     NodeType = "CRYPTO"
	NodeStorage    NodeType = "STORAGE"
	NodeQoS        NodeType = "QOS"
	NodeTelemetry  NodeType = "TELEMETRY"
	NodePort       NodeType = "PORT"
	NodeEVPN       NodeType = "EVPN"
	NodeBGPPeer    NodeType = "BGP_PEER"
	NodeECMPGroup  NodeType = "ECMP_GROUP"
)

type Vendor string

const (
	VendorNVIDIA    Vendor = "nvidia"
	VendorAMD       Vendor = "amd"
	VendorIntel     Vendor = "intel"
	VendorBroadcom  Vendor = "broadcom"
)

type FallbackMode string

const (
	FallbackHWOnly   FallbackMode = "hardware_only"
	FallbackSoftware FallbackMode = "software"
	FallbackSkip     FallbackMode = "skip"
)

// ---------------------------------------------------------------------------
// IR Graph (one per DPU per intent)
// ---------------------------------------------------------------------------

type Graph struct {
	GraphID      string   `json:"graph_id" yaml:"graph_id"`
	IntentID     string   `json:"intent_id" yaml:"intent_id"`
	IntentType   string   `json:"intent_type" yaml:"intent_type"`
	Generation   uint64   `json:"generation" yaml:"generation"`
	TargetNode   string   `json:"target_node" yaml:"target_node"`
	TargetVendor Vendor   `json:"target_vendor" yaml:"target_vendor"`
	Nodes        []*Node  `json:"nodes" yaml:"nodes"`
	Budget       *Budget  `json:"budget" yaml:"budget"`
}

// ---------------------------------------------------------------------------
// IR Node
// ---------------------------------------------------------------------------

type Node struct {
	NodeID       string            `json:"node_id" yaml:"node_id"`
	Type         NodeType          `json:"type" yaml:"type"`
	Params       map[string]any    `json:"params" yaml:"params"`
	Dependencies []string          `json:"dependencies,omitempty" yaml:"dependencies,omitempty"`
	Cost         ResourceCost      `json:"resource_cost" yaml:"resource_cost"`
	VendorHints  map[string]string `json:"vendor_hints,omitempty" yaml:"vendor_hints,omitempty"`
	Fallback     FallbackMode      `json:"fallback" yaml:"fallback"`
	State        string            `json:"state,omitempty" yaml:"state,omitempty"`
}

func (n *Node) String() string {
	return fmt.Sprintf("[%s] %s", n.Type, n.NodeID)
}

// ParamStr safely retrieves a string parameter.
func (n *Node) ParamStr(key string) string {
	if v, ok := n.Params[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// ParamInt safely retrieves an integer parameter.
func (n *Node) ParamInt(key string) int {
	if v, ok := n.Params[key]; ok {
		switch val := v.(type) {
		case int:
			return val
		case float64:
			return int(val)
		}
	}
	return 0
}

// ParamBool safely retrieves a boolean parameter.
func (n *Node) ParamBool(key string) bool {
	if v, ok := n.Params[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Resource Accounting
// ---------------------------------------------------------------------------

type ResourceCost struct {
	FlowEntries uint32 `json:"flow_entries" yaml:"flow_entries"`
	TCamEntries uint32 `json:"tcam_entries" yaml:"tcam_entries"`
	CTEntries   uint32 `json:"ct_entries" yaml:"ct_entries"`
	VNICount    uint32 `json:"vni_count" yaml:"vni_count"`
	VRFCount    uint32 `json:"vrf_count" yaml:"vrf_count"`
	VFCount     uint32 `json:"vf_count" yaml:"vf_count"`
	ACLRules    uint32 `json:"acl_rules" yaml:"acl_rules"`
	CryptoSAs   uint32 `json:"crypto_sas" yaml:"crypto_sas"`
}

type Budget struct {
	MaxFlowEntries uint32 `json:"max_flow_entries" yaml:"max_flow_entries"`
	MaxTCam        uint32 `json:"max_tcam" yaml:"max_tcam"`
	MaxCT          uint32 `json:"max_ct" yaml:"max_ct"`
	MaxVNIs        uint32 `json:"max_vnis" yaml:"max_vnis"`
	MaxVRFs        uint32 `json:"max_vrfs" yaml:"max_vrfs"`
	MaxVFs         uint32 `json:"max_vfs" yaml:"max_vfs"`
	MaxACLRules    uint32 `json:"max_acl_rules" yaml:"max_acl_rules"`
	MaxCryptoSAs   uint32 `json:"max_crypto_sas" yaml:"max_crypto_sas"`
}

// ---------------------------------------------------------------------------
// Compiled Plan (output of vendor backend)
// ---------------------------------------------------------------------------

type APICall struct {
	Sequence       uint32   `json:"sequence" yaml:"sequence"`
	IRNodeID       string   `json:"ir_node_id" yaml:"ir_node_id"`
	Method         string   `json:"method" yaml:"method"`
	Payload        string   `json:"payload,omitempty" yaml:"payload,omitempty"`
	DependsOn      []uint32 `json:"depends_on,omitempty" yaml:"depends_on,omitempty"`
	Idempotent     bool     `json:"idempotent" yaml:"idempotent"`
	RollbackMethod string   `json:"rollback_method,omitempty" yaml:"rollback_method,omitempty"`
}

type Plan struct {
	PlanID        string    `json:"plan_id" yaml:"plan_id"`
	GraphID       string    `json:"graph_id" yaml:"graph_id"`
	TargetNode    string    `json:"target_node" yaml:"target_node"`
	TargetVendor  Vendor    `json:"target_vendor" yaml:"target_vendor"`
	APICalls      []APICall `json:"api_calls" yaml:"api_calls"`
	FallbackNodes []string  `json:"fallback_nodes,omitempty" yaml:"fallback_nodes,omitempty"`
	TotalCost     ResourceCost `json:"total_cost" yaml:"total_cost"`
}
