package model

// FeatureID uniquely identifies an offloadable feature.
type FeatureID string

// Category groups features by domain.
type Category string

const (
	CategoryNetworking     Category = "networking"
	CategorySecurity       Category = "security"
	CategoryStorage        Category = "storage"
	CategoryVirtualization Category = "virtualization"
	CategoryTelemetry      Category = "telemetry"
)

// Placement indicates where a function runs.
type Placement string

const (
	PlacementDPU       Placement = "dpu"
	PlacementLeafSwitch Placement = "leaf-switch"
	PlacementEither    Placement = "either"
)

// --- Networking features ---
const (
	FeatureOVSOffload  FeatureID = "net.ovs-offload"
	FeatureConntrack   FeatureID = "net.conntrack"
	FeatureNAT         FeatureID = "net.nat"
	FeatureVXLAN       FeatureID = "net.vxlan"
	FeatureGRE         FeatureID = "net.gre"
	FeatureGeneve      FeatureID = "net.geneve"
	FeatureQoS         FeatureID = "net.qos"
	FeatureRSS         FeatureID = "net.rss"
	FeatureECMP        FeatureID = "net.ecmp"
	FeatureACL         FeatureID = "net.acl"
	FeatureL4LB        FeatureID = "net.l4-lb"
)

// --- Security features ---
const (
	FeatureIPsec           FeatureID = "sec.ipsec"
	FeatureTLS             FeatureID = "sec.tls"
	FeatureFirewall        FeatureID = "sec.firewall"
	FeatureMicroSeg        FeatureID = "sec.microseg"
	FeatureMACsec          FeatureID = "sec.macsec"
	FeatureDPI             FeatureID = "sec.dpi"
	FeatureSecureBoot      FeatureID = "sec.secure-boot"
)

// --- Storage features ---
const (
	FeatureNVMeoF       FeatureID = "stor.nvmeof"
	FeatureVirtioBlk    FeatureID = "stor.virtio-blk"
	FeatureCompression  FeatureID = "stor.compression"
	FeatureStorageEncrypt FeatureID = "stor.encryption"
)

// --- Virtualization features ---
const (
	FeatureSRIOV         FeatureID = "virt.sriov"
	FeatureVirtioNet     FeatureID = "virt.virtio-net"
	FeatureLiveMigration FeatureID = "virt.live-migration"
	FeatureVDPA          FeatureID = "virt.vdpa"
	FeatureScalableFn    FeatureID = "virt.scalable-fn"
)

// --- Telemetry features ---
const (
	FeatureSFlow        FeatureID = "tel.sflow"
	FeatureFlowCounters FeatureID = "tel.flow-counters"
	FeaturePTP          FeatureID = "tel.ptp"
	FeatureINT          FeatureID = "tel.int"
)

// --- Infrastructure features ---
const (
	FeatureRoCE     FeatureID = "infra.roce"
	FeatureChecksum FeatureID = "infra.checksum"
	FeatureTSO      FeatureID = "infra.tso"
)

// FeatureSpec describes a single offloadable feature.
type FeatureSpec struct {
	ID          FeatureID
	Name        string
	Category    Category
	Phase       Phase
	Placement   Placement
	Description string
	VendorImpl  map[Vendor]VendorImplementation
}

// VendorImplementation describes how a vendor implements a feature.
type VendorImplementation struct {
	Supported bool
	Method    string // e.g., "P4 pipeline", "ASAP2 eSwitch", "TruFlow"
	Notes     string
}

// FeatureCatalog holds the complete set of offloadable features.
type FeatureCatalog struct {
	Features map[FeatureID]FeatureSpec
}

// NewFeatureCatalog builds the master feature catalog with all vendor data.
func NewFeatureCatalog() *FeatureCatalog {
	c := &FeatureCatalog{Features: make(map[FeatureID]FeatureSpec)}
	c.registerAll()
	return c
}

// GetByPhase returns all features belonging to a given phase.
func (c *FeatureCatalog) GetByPhase(p Phase) []FeatureSpec {
	var out []FeatureSpec
	for _, f := range c.Features {
		if f.Phase == p {
			out = append(out, f)
		}
	}
	return out
}

// GetByCategory returns all features in a category.
func (c *FeatureCatalog) GetByCategory(cat Category) []FeatureSpec {
	var out []FeatureSpec
	for _, f := range c.Features {
		if f.Category == cat {
			out = append(out, f)
		}
	}
	return out
}

// GetByVendor returns all features supported by a vendor.
func (c *FeatureCatalog) GetByVendor(v Vendor) []FeatureSpec {
	var out []FeatureSpec
	for _, f := range c.Features {
		if impl, ok := f.VendorImpl[v]; ok && impl.Supported {
			out = append(out, f)
		}
	}
	return out
}

// SupportsFeature checks if a vendor supports a specific feature.
func (c *FeatureCatalog) SupportsFeature(v Vendor, id FeatureID) bool {
	f, ok := c.Features[id]
	if !ok {
		return false
	}
	impl, ok := f.VendorImpl[v]
	return ok && impl.Supported
}

func (c *FeatureCatalog) registerAll() {
	c.registerNetworking()
	c.registerSecurity()
	c.registerStorage()
	c.registerVirtualization()
	c.registerTelemetry()
	c.registerInfrastructure()
}

func (c *FeatureCatalog) registerNetworking() {
	c.Features[FeatureOVSOffload] = FeatureSpec{
		ID: FeatureOVSOffload, Name: "OVS/vSwitch Datapath Offload",
		Category: CategoryNetworking, Phase: Phase2, Placement: PlacementDPU,
		Description: "Full virtual switch forwarding in hardware",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "IPDK P4 pipeline", Notes: "OVS-DPDK via P4 match-action tables"},
			VendorNvidia:   {Supported: true, Method: "ASAP2 eSwitch", Notes: "TC-flower rules offloaded to ConnectX eSwitch"},
			VendorAMD:      {Supported: true, Method: "P4 pipeline", Notes: "Full vSwitch implemented in P4 ASIC"},
			VendorBroadcom: {Supported: true, Method: "TruFlow/TC-flower", Notes: "Flow offload via TruFlow engine"},
		},
	}
	c.Features[FeatureConntrack] = FeatureSpec{
		ID: FeatureConntrack, Name: "Connection Tracking",
		Category: CategoryNetworking, Phase: Phase2, Placement: PlacementDPU,
		Description: "Stateful per-flow connection tracking for firewall and NAT",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "P4 pipeline", Notes: "Hardware-assisted state tables"},
			VendorNvidia:   {Supported: true, Method: "eSwitch CT", Notes: "Kernel tc-ct offload"},
			VendorAMD:      {Supported: true, Method: "P4 pipeline", Notes: "Stateful tracking in pipeline stages"},
			VendorBroadcom: {Supported: true, Method: "TruFlow", Notes: "Connection tracking in TruFlow engine"},
		},
	}
	c.Features[FeatureNAT] = FeatureSpec{
		ID: FeatureNAT, Name: "NAT (SNAT/DNAT)",
		Category: CategoryNetworking, Phase: Phase2, Placement: PlacementDPU,
		Description: "Source and destination NAT for overlay traffic",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "P4 pipeline", Notes: "Header rewriting in P4"},
			VendorNvidia:   {Supported: true, Method: "eSwitch", Notes: "NAT alongside conntrack offload"},
			VendorAMD:      {Supported: true, Method: "P4 pipeline", Notes: "Programmed in P4 pipeline"},
			VendorBroadcom: {Supported: true, Method: "TruFlow", Notes: "NAT in TruFlow engine"},
		},
	}
	c.Features[FeatureVXLAN] = FeatureSpec{
		ID: FeatureVXLAN, Name: "VXLAN Tunnel Encap/Decap",
		Category: CategoryNetworking, Phase: Phase2, Placement: PlacementDPU,
		Description: "Line-rate VXLAN tunnel encapsulation and decapsulation",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "Hardware", Notes: "Hardware-accelerated tunnel termination"},
			VendorNvidia:   {Supported: true, Method: "Hardware", Notes: "Line-rate VXLAN offload"},
			VendorAMD:      {Supported: true, Method: "P4 pipeline", Notes: "Tunnel processing in P4"},
			VendorBroadcom: {Supported: true, Method: "Hardware", Notes: "Hardware VXLAN encap/decap"},
		},
	}
	c.Features[FeatureGRE] = FeatureSpec{
		ID: FeatureGRE, Name: "GRE Tunnel Encap/Decap",
		Category: CategoryNetworking, Phase: Phase2, Placement: PlacementDPU,
		Description: "Hardware GRE tunneling",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "Hardware"},
			VendorNvidia:   {Supported: true, Method: "Hardware"},
			VendorAMD:      {Supported: true, Method: "P4 pipeline"},
			VendorBroadcom: {Supported: true, Method: "Hardware"},
		},
	}
	c.Features[FeatureGeneve] = FeatureSpec{
		ID: FeatureGeneve, Name: "Geneve Tunnel Encap/Decap",
		Category: CategoryNetworking, Phase: Phase2, Placement: PlacementDPU,
		Description: "Geneve tunnel with TLV options support",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "Hardware"},
			VendorNvidia:   {Supported: true, Method: "Hardware", Notes: "Enhanced TLV in BF3"},
			VendorAMD:      {Supported: true, Method: "P4 pipeline", Notes: "Any tunnel type via P4"},
			VendorBroadcom: {Supported: true, Method: "Hardware"},
		},
	}
	c.Features[FeatureQoS] = FeatureSpec{
		ID: FeatureQoS, Name: "QoS / Traffic Shaping",
		Category: CategoryNetworking, Phase: Phase2, Placement: PlacementDPU,
		Description: "Hierarchical scheduling, per-flow rate limiting",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "NIC datapath", Notes: "TC-flower QoS offload"},
			VendorNvidia:   {Supported: true, Method: "eSwitch", Notes: "Per-flow and per-port rate limiting"},
			VendorAMD:      {Supported: true, Method: "Hardware", Notes: "Hierarchical QoS in pipeline"},
			VendorBroadcom: {Supported: true, Method: "Hardware", Notes: "Multi-level scheduling"},
		},
	}
	c.Features[FeatureRSS] = FeatureSpec{
		ID: FeatureRSS, Name: "RSS / Flow Steering",
		Category: CategoryNetworking, Phase: Phase1, Placement: PlacementDPU,
		Description: "Programmable receive-side scaling",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "P4 tables"},
			VendorNvidia:   {Supported: true, Method: "Hardware", Notes: "Toeplitz/XOR hash"},
			VendorAMD:      {Supported: true, Method: "P4 pipeline"},
			VendorBroadcom: {Supported: true, Method: "Hardware", Notes: "Programmable hash"},
		},
	}
	c.Features[FeatureECMP] = FeatureSpec{
		ID: FeatureECMP, Name: "ECMP (Per-Host)",
		Category: CategoryNetworking, Phase: Phase2, Placement: PlacementDPU,
		Description: "Hash-based equal-cost multi-path at DPU level",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "P4 tables"},
			VendorNvidia:   {Supported: true, Method: "eSwitch Hardware"},
			VendorAMD:      {Supported: true, Method: "P4 pipeline"},
			VendorBroadcom: {Supported: true, Method: "Hardware"},
		},
	}
	c.Features[FeatureACL] = FeatureSpec{
		ID: FeatureACL, Name: "ACLs (L2-L4)",
		Category: CategoryNetworking, Phase: Phase1, Placement: PlacementDPU,
		Description: "Access control lists with thousands of rules",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "P4 match-action tables"},
			VendorNvidia:   {Supported: true, Method: "TC-flower eSwitch"},
			VendorAMD:      {Supported: true, Method: "P4 pipeline", Notes: "Very large table capacity"},
			VendorBroadcom: {Supported: true, Method: "Hardware TCAM"},
		},
	}
	c.Features[FeatureL4LB] = FeatureSpec{
		ID: FeatureL4LB, Name: "L4 Load Balancing",
		Category: CategoryNetworking, Phase: Phase4, Placement: PlacementEither,
		Description: "Maglev-style L4 load balancing on DPU",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "P4 pipeline"},
			VendorNvidia:   {Supported: true, Method: "DOCA application"},
			VendorAMD:      {Supported: true, Method: "P4 pipeline", Notes: "Best for distributed LB"},
			VendorBroadcom: {Supported: true, Method: "TruFlow"},
		},
	}
}

func (c *FeatureCatalog) registerSecurity() {
	c.Features[FeatureIPsec] = FeatureSpec{
		ID: FeatureIPsec, Name: "Inline IPsec",
		Category: CategorySecurity, Phase: Phase1, Placement: PlacementDPU,
		Description: "AES-GCM-128/256 IPsec at line rate",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "Crypto engines", Notes: "Inline + lookaside via QAT"},
			VendorNvidia:   {Supported: true, Method: "Crypto engines", Notes: "Full inline IPsec"},
			VendorAMD:      {Supported: true, Method: "Dedicated crypto", Notes: "Inline at line rate"},
			VendorBroadcom: {Supported: true, Method: "Crypto engines", Notes: "AES-GCM, AES-CBC, SHA"},
		},
	}
	c.Features[FeatureTLS] = FeatureSpec{
		ID: FeatureTLS, Name: "TLS/SSL Offload",
		Category: CategorySecurity, Phase: Phase1, Placement: PlacementDPU,
		Description: "kTLS record-layer symmetric crypto offload",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "QAT", Notes: "AES-GCM via kTLS"},
			VendorNvidia:   {Supported: true, Method: "Inline TLS", Notes: "TLS 1.3 on BF3"},
			VendorAMD:      {Supported: true, Method: "Crypto engine"},
			VendorBroadcom: {Supported: true, Method: "Inline TLS", Notes: "TLS 1.2/1.3"},
		},
	}
	c.Features[FeatureFirewall] = FeatureSpec{
		ID: FeatureFirewall, Name: "Stateful Firewall",
		Category: CategorySecurity, Phase: Phase2, Placement: PlacementDPU,
		Description: "Conntrack + ACL for iptables/nftables offload",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "P4 + conntrack"},
			VendorNvidia:   {Supported: true, Method: "eSwitch + CT"},
			VendorAMD:      {Supported: true, Method: "P4 pipeline", Notes: "Native stateful firewall"},
			VendorBroadcom: {Supported: true, Method: "TruFlow + CT"},
		},
	}
	c.Features[FeatureMicroSeg] = FeatureSpec{
		ID: FeatureMicroSeg, Name: "Micro-segmentation",
		Category: CategorySecurity, Phase: Phase2, Placement: PlacementDPU,
		Description: "Per-VM/container security policy enforcement",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "P4 + ACL", Notes: "Policy before traffic reaches host"},
			VendorNvidia:   {Supported: true, Method: "eSwitch + OVN"},
			VendorAMD:      {Supported: true, Method: "P4 pipeline", Notes: "Core design principle"},
			VendorBroadcom: {Supported: true, Method: "TruFlow + OVS"},
		},
	}
	c.Features[FeatureMACsec] = FeatureSpec{
		ID: FeatureMACsec, Name: "MACsec (802.1AE)",
		Category: CategorySecurity, Phase: Phase1, Placement: PlacementDPU,
		Description: "Link-level encryption",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: false, Notes: "Not documented for IPU"},
			VendorNvidia:   {Supported: true, Method: "Hardware", Notes: "BF3 only"},
			VendorAMD:      {Supported: true, Method: "Hardware", Notes: "Naples generation"},
			VendorBroadcom: {Supported: true, Method: "Hardware", Notes: "All generations"},
		},
	}
	c.Features[FeatureDPI] = FeatureSpec{
		ID: FeatureDPI, Name: "Deep Packet Inspection / Regex",
		Category: CategorySecurity, Phase: Phase4, Placement: PlacementDPU,
		Description: "Line-rate pattern matching for IDS/IPS",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: false, Notes: "No dedicated regex engine"},
			VendorNvidia:   {Supported: true, Method: "RXP engine", Notes: "Hardware regex accelerator"},
			VendorAMD:      {Supported: false, Notes: "Limited P4 parser matching"},
			VendorBroadcom: {Supported: false, Notes: "No dedicated DPI engine"},
		},
	}
	c.Features[FeatureSecureBoot] = FeatureSpec{
		ID: FeatureSecureBoot, Name: "Secure Boot / HW Root of Trust",
		Category: CategorySecurity, Phase: Phase1, Placement: PlacementDPU,
		Description: "Independent trust chain on DPU silicon",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "ARM secure boot"},
			VendorNvidia:   {Supported: true, Method: "Hardware RoT", Notes: "Remote attestation"},
			VendorAMD:      {Supported: true, Method: "Hardware RoT"},
			VendorBroadcom: {Supported: true, Method: "Hardware RoT", Notes: "Signed firmware"},
		},
	}
}

func (c *FeatureCatalog) registerStorage() {
	c.Features[FeatureNVMeoF] = FeatureSpec{
		ID: FeatureNVMeoF, Name: "NVMe-oF",
		Category: CategoryStorage, Phase: Phase3, Placement: PlacementDPU,
		Description: "Remote storage presented as local NVMe devices",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "HW engine", Notes: "Dedicated NVMe-oF target ASIC logic"},
			VendorNvidia:   {Supported: true, Method: "SNAP", Notes: "Software-defined on ARM + ASIC assist"},
			VendorAMD:      {Supported: true, Method: "SW on ARM", Notes: "ARM cores handle storage path"},
			VendorBroadcom: {Supported: true, Method: "HW-assisted", Notes: "Hardware acceleration for NVMe-oF"},
		},
	}
	c.Features[FeatureVirtioBlk] = FeatureSpec{
		ID: FeatureVirtioBlk, Name: "virtio-blk Emulation",
		Category: CategoryStorage, Phase: Phase3, Placement: PlacementDPU,
		Description: "Virtualized block storage for guest VMs",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "Hardware", Notes: "ASIC-accelerated virtio-blk"},
			VendorNvidia:   {Supported: true, Method: "SNAP", Notes: "Transparent to guest"},
			VendorAMD:      {Supported: true, Method: "Hardware"},
			VendorBroadcom: {Supported: true, Method: "Hardware", Notes: "Thor generation"},
		},
	}
	c.Features[FeatureCompression] = FeatureSpec{
		ID: FeatureCompression, Name: "Inline Compression",
		Category: CategoryStorage, Phase: Phase3, Placement: PlacementDPU,
		Description: "LZ4/deflate hardware compression/decompression",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "QAT", Notes: "Integrated on-die, LZ4/deflate/zstd"},
			VendorNvidia:   {Supported: true, Method: "BF3 engine", Notes: "Dedicated compress/decompress"},
			VendorAMD:      {Supported: true, Method: "HW engine"},
			VendorBroadcom: {Supported: true, Method: "HW engine", Notes: "LZ4/deflate"},
		},
	}
	c.Features[FeatureStorageEncrypt] = FeatureSpec{
		ID: FeatureStorageEncrypt, Name: "Storage Encryption",
		Category: CategoryStorage, Phase: Phase3, Placement: PlacementDPU,
		Description: "AES-XTS for data-at-rest encryption",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "Crypto engines"},
			VendorNvidia:   {Supported: true, Method: "Crypto engines"},
			VendorAMD:      {Supported: true, Method: "Crypto engines"},
			VendorBroadcom: {Supported: true, Method: "Crypto engines"},
		},
	}
}

func (c *FeatureCatalog) registerVirtualization() {
	c.Features[FeatureSRIOV] = FeatureSpec{
		ID: FeatureSRIOV, Name: "SR-IOV",
		Category: CategoryVirtualization, Phase: Phase3, Placement: PlacementDPU,
		Description: "Virtual Functions for VM passthrough",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "Hardware SR-IOV"},
			VendorNvidia:   {Supported: true, Method: "Hardware SR-IOV", Notes: "Up to 1024 VFs"},
			VendorAMD:      {Supported: true, Method: "Hardware SR-IOV"},
			VendorBroadcom: {Supported: true, Method: "Hardware SR-IOV", Notes: "Up to 1024 VFs"},
		},
	}
	c.Features[FeatureVirtioNet] = FeatureSpec{
		ID: FeatureVirtioNet, Name: "virtio-net Acceleration",
		Category: CategoryVirtualization, Phase: Phase3, Placement: PlacementDPU,
		Description: "Hardware virtio network device emulation",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "Hardware virtio"},
			VendorNvidia:   {Supported: true, Method: "SNAP"},
			VendorAMD:      {Supported: true, Method: "Hardware virtio"},
			VendorBroadcom: {Supported: true, Method: "Hardware virtio", Notes: "Thor generation"},
		},
	}
	c.Features[FeatureLiveMigration] = FeatureSpec{
		ID: FeatureLiveMigration, Name: "Live Migration Support",
		Category: CategoryVirtualization, Phase: Phase3, Placement: PlacementDPU,
		Description: "Stateful flow table sync during VM migration",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "Firmware coordination"},
			VendorNvidia:   {Supported: true, Method: "SNAP + CT sync"},
			VendorAMD:      {Supported: true, Method: "Flow table sync"},
			VendorBroadcom: {Supported: true, Method: "HW virtio + failover"},
		},
	}
	c.Features[FeatureVDPA] = FeatureSpec{
		ID: FeatureVDPA, Name: "vDPA",
		Category: CategoryVirtualization, Phase: Phase3, Placement: PlacementDPU,
		Description: "vhost Data Path Acceleration",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "Native vDPA"},
			VendorNvidia:   {Supported: true, Method: "VFIO/vDPA"},
			VendorAMD:      {Supported: true, Method: "vDPA"},
			VendorBroadcom: {Supported: true, Method: "vDPA"},
		},
	}
	c.Features[FeatureScalableFn] = FeatureSpec{
		ID: FeatureScalableFn, Name: "Scalable Functions",
		Category: CategoryVirtualization, Phase: Phase4, Placement: PlacementDPU,
		Description: "Lightweight alternative to SR-IOV VFs",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: false},
			VendorNvidia:   {Supported: true, Method: "Sub-functions (SFs)", Notes: "Up to thousands"},
			VendorAMD:      {Supported: false},
			VendorBroadcom: {Supported: false},
		},
	}
}

func (c *FeatureCatalog) registerTelemetry() {
	c.Features[FeatureSFlow] = FeatureSpec{
		ID: FeatureSFlow, Name: "Packet Sampling (sFlow/IPFIX)",
		Category: CategoryTelemetry, Phase: Phase1, Placement: PlacementDPU,
		Description: "Hardware-assisted sampling and export",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "ARM cores + HW triggers"},
			VendorNvidia:   {Supported: true, Method: "Hardware port mirroring"},
			VendorAMD:      {Supported: true, Method: "P4 pipeline"},
			VendorBroadcom: {Supported: true, Method: "Hardware sampling"},
		},
	}
	c.Features[FeatureFlowCounters] = FeatureSpec{
		ID: FeatureFlowCounters, Name: "Per-Flow Counters",
		Category: CategoryTelemetry, Phase: Phase1, Placement: PlacementDPU,
		Description: "Hardware flow monitoring and statistics",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "P4 pipeline counters"},
			VendorNvidia:   {Supported: true, Method: "eSwitch counters"},
			VendorAMD:      {Supported: true, Method: "P4 counters", Notes: "Deep per-flow visibility"},
			VendorBroadcom: {Supported: true, Method: "Hardware counters"},
		},
	}
	c.Features[FeaturePTP] = FeatureSpec{
		ID: FeaturePTP, Name: "PTP/IEEE 1588 Timestamping",
		Category: CategoryTelemetry, Phase: Phase1, Placement: PlacementDPU,
		Description: "Precision hardware timestamps",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "Hardware PTP"},
			VendorNvidia:   {Supported: true, Method: "Hardware PTP"},
			VendorAMD:      {Supported: true, Method: "Hardware PTP"},
			VendorBroadcom: {Supported: true, Method: "Hardware PTP"},
		},
	}
	c.Features[FeatureINT] = FeatureSpec{
		ID: FeatureINT, Name: "In-band Network Telemetry",
		Category: CategoryTelemetry, Phase: Phase4, Placement: PlacementEither,
		Description: "INT header insertion/extraction",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "P4 programmable"},
			VendorNvidia:   {Supported: true, Method: "IFA (In-band Flow Analyzer)"},
			VendorAMD:      {Supported: true, Method: "P4 programmable"},
			VendorBroadcom: {Supported: false, Notes: "Limited; more switch-oriented"},
		},
	}
}

func (c *FeatureCatalog) registerInfrastructure() {
	c.Features[FeatureRoCE] = FeatureSpec{
		ID: FeatureRoCE, Name: "RoCEv2 (RDMA)",
		Category: CategoryTelemetry, Phase: Phase1, Placement: PlacementDPU,
		Description: "Full RDMA over Converged Ethernet",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "Integrated RoCE engine"},
			VendorNvidia:   {Supported: true, Method: "ConnectX-class", Notes: "Industry-leading"},
			VendorAMD:      {Supported: true, Method: "Hardware RoCE"},
			VendorBroadcom: {Supported: true, Method: "Hardware RoCE", Notes: "DCQCN, ECN support"},
		},
	}
	c.Features[FeatureChecksum] = FeatureSpec{
		ID: FeatureChecksum, Name: "Checksum Offload",
		Category: CategoryTelemetry, Phase: Phase1, Placement: PlacementDPU,
		Description: "L3/L4 checksum computation (IPv4, TCP, UDP)",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "Hardware"},
			VendorNvidia:   {Supported: true, Method: "Hardware"},
			VendorAMD:      {Supported: true, Method: "Hardware"},
			VendorBroadcom: {Supported: true, Method: "Hardware"},
		},
	}
	c.Features[FeatureTSO] = FeatureSpec{
		ID: FeatureTSO, Name: "TSO/LRO/GRO",
		Category: CategoryTelemetry, Phase: Phase1, Placement: PlacementDPU,
		Description: "Segmentation and receive offloads",
		VendorImpl: map[Vendor]VendorImplementation{
			VendorIntel:    {Supported: true, Method: "Hardware"},
			VendorNvidia:   {Supported: true, Method: "Hardware"},
			VendorAMD:      {Supported: true, Method: "Hardware"},
			VendorBroadcom: {Supported: true, Method: "Hardware"},
		},
	}
}
