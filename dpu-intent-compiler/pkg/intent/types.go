package intent

// VPCIntent is the primary declarative intent for overlay networking.
type VPCIntent struct {
	APIVersion string   `yaml:"apiVersion"`
	Kind       string   `yaml:"kind"`
	Metadata   Metadata `yaml:"metadata"`
	Spec       VPCSpec  `yaml:"spec"`
}

type VPCSpec struct {
	TenantID       string          `yaml:"tenantId"`
	VPCName        string          `yaml:"vpcName"`
	VNI            int             `yaml:"vni"`
	VRFName        string          `yaml:"vrfName"`
	Subnets        []SubnetSpec    `yaml:"subnets"`
	Peerings       []PeeringSpec   `yaml:"peerings,omitempty"`
	EVPN           EVPNSpec        `yaml:"evpn"`
	BGPUnderlay    BGPUnderlaySpec `yaml:"bgpUnderlay"`
	Placement      PlacementSpec   `yaml:"placement"`
	OverlayMTU     int             `yaml:"overlayMtu,omitempty"`
	UnderlayMTU    int             `yaml:"underlayMtu,omitempty"`
	AnycastGateway *AnycastGWSpec  `yaml:"anycastGateway,omitempty"`
}

type SubnetSpec struct {
	Name           string `yaml:"name"`
	CIDR           string `yaml:"cidr"`
	Gateway        string `yaml:"gateway"`
	VlanID         int    `yaml:"vlanId"`
	L2VNI          int    `yaml:"l2vni,omitempty"`
	ARPSuppression bool   `yaml:"arpSuppression,omitempty"`
}

type PeeringSpec struct {
	RemoteVPC string `yaml:"remoteVPC"`
	Direction string `yaml:"direction"`
}

type EVPNSpec struct {
	RouteTargets       []string `yaml:"routeTargets"`
	RouteDistinguisher string   `yaml:"routeDistinguisher"`
	AdvertiseAllVNI    bool     `yaml:"advertiseAllVni,omitempty"`
	AdvertiseDefaultGW bool     `yaml:"advertiseDefaultGw,omitempty"`
}

type BGPUnderlaySpec struct {
	LocalAS       int    `yaml:"localAs,omitempty"`
	PeerGroup     string `yaml:"peerGroup,omitempty"`
	Unnumbered    bool   `yaml:"unnumbered"`
	BFD           bool   `yaml:"bfd"`
	ECMP          bool   `yaml:"ecmp"`
	ASpathIgnore  bool   `yaml:"aspathIgnore"`
	MaxPaths      int    `yaml:"maxPaths,omitempty"`
}

type AnycastGWSpec struct {
	VirtualMAC string `yaml:"virtualMac"`
}

// SecurityPolicyIntent defines firewall and encryption policy.
type SecurityPolicyIntent struct {
	APIVersion string             `yaml:"apiVersion"`
	Kind       string             `yaml:"kind"`
	Metadata   Metadata           `yaml:"metadata"`
	Spec       SecurityPolicySpec `yaml:"spec"`
}

type SecurityPolicySpec struct {
	TargetVPC     string         `yaml:"targetVPC"`
	Rules         []FirewallRule `yaml:"rules"`
	Encryption    *EncryptionSpec `yaml:"encryption,omitempty"`
	ConnTrack     *ConnTrackSpec  `yaml:"conntrack,omitempty"`
	DefaultAction string         `yaml:"defaultAction,omitempty"`
}

type FirewallRule struct {
	Name      string        `yaml:"name"`
	Priority  int           `yaml:"priority"`
	Direction string        `yaml:"direction"`
	Match     FirewallMatch `yaml:"match"`
	Action    string        `yaml:"action"`
	Stateful  bool          `yaml:"stateful,omitempty"`
}

type FirewallMatch struct {
	Protocol string `yaml:"protocol,omitempty"`
	SrcCIDR  string `yaml:"srcCidr,omitempty"`
	DstCIDR  string `yaml:"dstCidr,omitempty"`
	DstPort  int    `yaml:"dstPort,omitempty"`
	SrcPort  int    `yaml:"srcPort,omitempty"`
}

type EncryptionSpec struct {
	IPsecEnabled bool   `yaml:"ipsecEnabled"`
	IPsecMode    string `yaml:"ipsecMode,omitempty"`
	Cipher       string `yaml:"cipher,omitempty"`
}

type ConnTrackSpec struct {
	Enabled              bool   `yaml:"enabled"`
	TimeoutEstablishedSec int   `yaml:"timeoutEstablishedSec,omitempty"`
	TimeoutNewSec        int    `yaml:"timeoutNewSec,omitempty"`
	MaxConnections       uint64 `yaml:"maxConnections,omitempty"`
}

// Shared types
type Metadata struct {
	Name      string            `yaml:"name"`
	Namespace string            `yaml:"namespace,omitempty"`
	Labels    map[string]string `yaml:"labels,omitempty"`
}

type PlacementSpec struct {
	Nodes []string `yaml:"nodes"`
}
