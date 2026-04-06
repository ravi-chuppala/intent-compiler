package model

import "fmt"

// Phase represents a migration phase for DPU offloading.
type Phase int

const (
	Phase1 Phase = 1 // Observability & Stateless Security
	Phase2 Phase = 2 // Overlay Networking
	Phase3 Phase = 3 // Storage & Virtualization
	Phase4 Phase = 4 // Full Disaggregation
)

var AllPhases = []Phase{Phase1, Phase2, Phase3, Phase4}

// PhaseInfo describes a migration phase.
type PhaseInfo struct {
	Phase       Phase
	Name        string
	Risk        string
	Description string
	Features    []FeatureID
}

func GetPhaseInfo(p Phase) PhaseInfo {
	switch p {
	case Phase1:
		return PhaseInfo{
			Phase: Phase1, Name: "Observability & Stateless Security", Risk: "LOW",
			Description: "Telemetry, IPsec, MACsec, ACLs, checksum/TSO — additive functions with no forwarding impact",
			Features: []FeatureID{
				FeatureSFlow, FeatureFlowCounters, FeaturePTP,
				FeatureIPsec, FeatureTLS, FeatureMACsec, FeatureSecureBoot,
				FeatureACL, FeatureRSS,
				FeatureRoCE, FeatureChecksum, FeatureTSO,
			},
		}
	case Phase2:
		return PhaseInfo{
			Phase: Phase2, Name: "Overlay Networking", Risk: "MEDIUM",
			Description: "OVS offload, conntrack, NAT, tunnels, QoS, micro-segmentation — DPU failure can isolate VMs",
			Features: []FeatureID{
				FeatureOVSOffload, FeatureConntrack, FeatureNAT,
				FeatureVXLAN, FeatureGRE, FeatureGeneve,
				FeatureQoS, FeatureECMP,
				FeatureFirewall, FeatureMicroSeg,
			},
		}
	case Phase3:
		return PhaseInfo{
			Phase: Phase3, Name: "Storage & Virtualization", Risk: "MEDIUM-HIGH",
			Description: "NVMe-oF, virtio, compression, SR-IOV, live migration — storage path failures are critical",
			Features: []FeatureID{
				FeatureNVMeoF, FeatureVirtioBlk, FeatureCompression, FeatureStorageEncrypt,
				FeatureSRIOV, FeatureVirtioNet, FeatureLiveMigration, FeatureVDPA,
			},
		}
	case Phase4:
		return PhaseInfo{
			Phase: Phase4, Name: "Full Disaggregation", Risk: "HIGH",
			Description: "L4 LB, DPI, custom protocols, GPUDirect, service chaining — requires mature orchestration",
			Features: []FeatureID{
				FeatureL4LB, FeatureDPI, FeatureINT, FeatureScalableFn,
			},
		}
	default:
		return PhaseInfo{Phase: p, Name: "Unknown"}
	}
}

func (p Phase) String() string {
	info := GetPhaseInfo(p)
	return fmt.Sprintf("Phase %d: %s (%s risk)", p, info.Name, info.Risk)
}
