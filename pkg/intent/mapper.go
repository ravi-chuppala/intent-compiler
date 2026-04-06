package intent

import (
	"fmt"

	"github.com/ravi/intent-compiler/pkg/bridge"
	"github.com/ravi/intent-compiler/pkg/model"
)

// Operation represents a single atomic offload operation derived from an intent.
type Operation struct {
	Feature    model.FeatureID
	Category   model.Category
	Phase      model.Phase
	Action     string
	Config     interface{} // bridge config struct (OVSConfig, IPsecConfig, etc.)
	DeviceID   string
	Vendor     model.Vendor
}

// Mapper decomposes high-level intents into atomic offload operations
// and maps them to vendor-specific bridge configurations.
type Mapper struct {
	catalog *model.FeatureCatalog
}

func NewMapper(catalog *model.FeatureCatalog) *Mapper {
	return &Mapper{catalog: catalog}
}

// MapIntent takes a parsed intent and produces a list of operations.
func (m *Mapper) MapIntent(intent *model.Intent, device model.DPUDevice) ([]Operation, error) {
	switch intent.Kind {
	case model.IntentNetworking:
		return m.mapNetworking(intent, device)
	case model.IntentSecurity:
		return m.mapSecurity(intent, device)
	case model.IntentStorage:
		return m.mapStorage(intent, device)
	case model.IntentTelemetry:
		return m.mapTelemetry(intent, device)
	case model.IntentVirtualization:
		return m.mapVirtualization(intent, device)
	default:
		return nil, fmt.Errorf("unsupported intent kind: %q", intent.Kind)
	}
}

func (m *Mapper) mapNetworking(intent *model.Intent, device model.DPUDevice) ([]Operation, error) {
	var ops []Operation

	switch intent.Spec.Action {
	case "offload-vswitch":
		ops = append(ops, Operation{
			Feature:  model.FeatureOVSOffload,
			Category: model.CategoryNetworking,
			Phase:    model.Phase2,
			Action:   "configure",
			DeviceID: device.ID,
			Vendor:   device.Vendor,
			Config: bridge.OVSConfig{
				BridgeName:      "br-int",
				EnableConntrack: containsFeature(intent.Spec.Features, "connection-tracking"),
				EnableNAT:       containsFeature(intent.Spec.Features, "nat"),
			},
		})

		// Add tunnel offload if specified
		for _, t := range intent.Spec.Tunnels {
			featureID := tunnelTypeToFeature(t.Type)
			ops = append(ops, Operation{
				Feature:  featureID,
				Category: model.CategoryNetworking,
				Phase:    model.Phase2,
				Action:   "configure",
				DeviceID: device.ID,
				Vendor:   device.Vendor,
				Config: bridge.TunnelConfig{
					Type:     t.Type,
					VNI:      t.VNI,
					LocalIP:  t.LocalIP,
					RemoteIP: t.RemoteIP,
					DstPort:  t.DstPort,
				},
			})
		}

		// Add conntrack if requested
		if containsFeature(intent.Spec.Features, "connection-tracking") {
			ops = append(ops, Operation{
				Feature:  model.FeatureConntrack,
				Category: model.CategoryNetworking,
				Phase:    model.Phase2,
				Action:   "enable",
				DeviceID: device.ID,
				Vendor:   device.Vendor,
			})
		}

		// Add NAT if requested
		if containsFeature(intent.Spec.Features, "nat") && intent.Spec.NAT != nil {
			ops = append(ops, Operation{
				Feature:  model.FeatureNAT,
				Category: model.CategoryNetworking,
				Phase:    model.Phase2,
				Action:   "configure",
				DeviceID: device.ID,
				Vendor:   device.Vendor,
				Config: bridge.NATConfig{
					Type:       intent.Spec.NAT.Type,
					ExternalIP: intent.Spec.NAT.ExternalIP,
					InternalIP: intent.Spec.NAT.InternalIP,
					PortRange:  intent.Spec.NAT.PortRange,
				},
			})
		}

	case "configure-acl":
		var rules []bridge.ACLRule
		for _, r := range intent.Spec.ACLs {
			rules = append(rules, bridge.ACLRule{
				Priority:  r.Priority,
				Direction: r.Direction,
				SrcIP:     r.SrcIP,
				DstIP:     r.DstIP,
				SrcPort:   r.SrcPort,
				DstPort:   r.DstPort,
				Protocol:  r.Protocol,
				Action:    r.Action,
			})
		}
		ops = append(ops, Operation{
			Feature:  model.FeatureACL,
			Category: model.CategoryNetworking,
			Phase:    model.Phase1,
			Action:   "configure",
			DeviceID: device.ID,
			Vendor:   device.Vendor,
			Config:   rules,
		})

	case "configure-qos":
		if intent.Spec.QoS != nil {
			ops = append(ops, Operation{
				Feature:  model.FeatureQoS,
				Category: model.CategoryNetworking,
				Phase:    model.Phase2,
				Action:   "configure",
				DeviceID: device.ID,
				Vendor:   device.Vendor,
				Config: bridge.QoSConfig{
					MaxRateMbps:   intent.Spec.QoS.MaxRateMbps,
					BurstSizeKB:   intent.Spec.QoS.BurstSizeKB,
					PriorityQueue: intent.Spec.QoS.PriorityQueue,
				},
			})
		}

	case "configure-tunnel":
		for _, t := range intent.Spec.Tunnels {
			ops = append(ops, Operation{
				Feature:  tunnelTypeToFeature(t.Type),
				Category: model.CategoryNetworking,
				Phase:    model.Phase2,
				Action:   "configure",
				DeviceID: device.ID,
				Vendor:   device.Vendor,
				Config: bridge.TunnelConfig{
					Type:     t.Type,
					VNI:      t.VNI,
					LocalIP:  t.LocalIP,
					RemoteIP: t.RemoteIP,
					DstPort:  t.DstPort,
				},
			})
		}

	default:
		return nil, fmt.Errorf("unsupported networking action: %q", intent.Spec.Action)
	}

	return ops, nil
}

func (m *Mapper) mapSecurity(intent *model.Intent, device model.DPUDevice) ([]Operation, error) {
	var ops []Operation

	switch intent.Spec.Action {
	case "encrypt":
		switch intent.Spec.Method {
		case "ipsec":
			cipher := intent.Spec.Cipher
			if cipher == "" {
				cipher = "aes-gcm-256"
			}
			ops = append(ops, Operation{
				Feature:  model.FeatureIPsec,
				Category: model.CategorySecurity,
				Phase:    model.Phase1,
				Action:   "configure",
				DeviceID: device.ID,
				Vendor:   device.Vendor,
				Config: bridge.IPsecConfig{
					Mode:      "tunnel",
					Cipher:    cipher,
					Direction: "both",
				},
			})
		case "macsec":
			ops = append(ops, Operation{
				Feature:  model.FeatureMACsec,
				Category: model.CategorySecurity,
				Phase:    model.Phase1,
				Action:   "configure",
				DeviceID: device.ID,
				Vendor:   device.Vendor,
				Config: bridge.MACsecConfig{
					CipherSuite: intent.Spec.Cipher,
					Enabled:     true,
				},
			})
		case "tls":
			ops = append(ops, Operation{
				Feature:  model.FeatureTLS,
				Category: model.CategorySecurity,
				Phase:    model.Phase1,
				Action:   "configure",
				DeviceID: device.ID,
				Vendor:   device.Vendor,
			})
		default:
			return nil, fmt.Errorf("unsupported encryption method: %q", intent.Spec.Method)
		}

	case "firewall":
		var rules []bridge.FirewallRule
		for _, r := range intent.Spec.ACLs {
			rules = append(rules, bridge.FirewallRule{
				Priority: r.Priority,
				SrcIP:    r.SrcIP,
				DstIP:    r.DstIP,
				SrcPort:  r.SrcPort,
				DstPort:  r.DstPort,
				Protocol: r.Protocol,
				Action:   r.Action,
				Stateful: true,
			})
		}
		ops = append(ops, Operation{
			Feature:  model.FeatureFirewall,
			Category: model.CategorySecurity,
			Phase:    model.Phase2,
			Action:   "configure",
			DeviceID: device.ID,
			Vendor:   device.Vendor,
			Config:   rules,
		})

	case "microsegment":
		ops = append(ops, Operation{
			Feature:  model.FeatureMicroSeg,
			Category: model.CategorySecurity,
			Phase:    model.Phase2,
			Action:   "configure",
			DeviceID: device.ID,
			Vendor:   device.Vendor,
		})

	default:
		return nil, fmt.Errorf("unsupported security action: %q", intent.Spec.Action)
	}

	return ops, nil
}

func (m *Mapper) mapStorage(intent *model.Intent, device model.DPUDevice) ([]Operation, error) {
	var ops []Operation

	switch intent.Spec.Action {
	case "configure-nvmeof":
		if intent.Spec.NVMeoF != nil {
			port := intent.Spec.NVMeoF.TargetPort
			if port == 0 {
				port = 4420
			}
			ops = append(ops, Operation{
				Feature:  model.FeatureNVMeoF,
				Category: model.CategoryStorage,
				Phase:    model.Phase3,
				Action:   "configure",
				DeviceID: device.ID,
				Vendor:   device.Vendor,
				Config: bridge.NVMeoFConfig{
					Transport:  intent.Spec.NVMeoF.Transport,
					TargetIP:   intent.Spec.NVMeoF.TargetIP,
					TargetPort: port,
					NQN:        intent.Spec.NVMeoF.NQN,
					Namespace:  intent.Spec.NVMeoF.Namespace,
				},
			})
		}

	case "configure-compression":
		if intent.Spec.Compression != nil {
			ops = append(ops, Operation{
				Feature:  model.FeatureCompression,
				Category: model.CategoryStorage,
				Phase:    model.Phase3,
				Action:   "configure",
				DeviceID: device.ID,
				Vendor:   device.Vendor,
				Config: bridge.CompressionConfig{
					Algorithm: intent.Spec.Compression.Algorithm,
					Level:     intent.Spec.Compression.Level,
					Inline:    true,
				},
			})
		}

	default:
		return nil, fmt.Errorf("unsupported storage action: %q", intent.Spec.Action)
	}

	return ops, nil
}

func (m *Mapper) mapTelemetry(intent *model.Intent, device model.DPUDevice) ([]Operation, error) {
	var ops []Operation

	switch intent.Spec.Action {
	case "configure-sampling":
		if intent.Spec.Sampling != nil {
			exportFormat := intent.Spec.Sampling.Type
			if exportFormat == "" {
				exportFormat = "sflow"
			}
			ops = append(ops, Operation{
				Feature:  model.FeatureSFlow,
				Category: model.CategoryTelemetry,
				Phase:    model.Phase1,
				Action:   "configure",
				DeviceID: device.ID,
				Vendor:   device.Vendor,
				Config: bridge.TelemetryConfig{
					SFlowEnabled:  true,
					SFlowRate:     intent.Spec.Sampling.Rate,
					CollectorIP:   intent.Spec.Sampling.CollectorIP,
					CollectorPort: intent.Spec.Sampling.CollectorPort,
					FlowCounters:  true,
					PTPEnabled:    true,
					ExportFormat:  exportFormat,
				},
			})
		}

	case "enable-counters":
		ops = append(ops, Operation{
			Feature:  model.FeatureFlowCounters,
			Category: model.CategoryTelemetry,
			Phase:    model.Phase1,
			Action:   "enable",
			DeviceID: device.ID,
			Vendor:   device.Vendor,
			Config: bridge.TelemetryConfig{
				FlowCounters: true,
			},
		})

	default:
		return nil, fmt.Errorf("unsupported telemetry action: %q", intent.Spec.Action)
	}

	return ops, nil
}

func (m *Mapper) mapVirtualization(intent *model.Intent, device model.DPUDevice) ([]Operation, error) {
	var ops []Operation

	switch intent.Spec.Action {
	case "configure-sriov":
		ops = append(ops, Operation{
			Feature:  model.FeatureSRIOV,
			Category: model.CategoryVirtualization,
			Phase:    model.Phase3,
			Action:   "configure",
			DeviceID: device.ID,
			Vendor:   device.Vendor,
			Config: bridge.SRIOVConfig{
				NumVFs:     16,
				TrustMode:  true,
				SpoofCheck: true,
			},
		})

	default:
		return nil, fmt.Errorf("unsupported virtualization action: %q", intent.Spec.Action)
	}

	return ops, nil
}

func containsFeature(features []string, name string) bool {
	for _, f := range features {
		if f == name {
			return true
		}
	}
	return false
}

func tunnelTypeToFeature(tunnelType string) model.FeatureID {
	switch tunnelType {
	case "vxlan":
		return model.FeatureVXLAN
	case "gre":
		return model.FeatureGRE
	case "geneve":
		return model.FeatureGeneve
	default:
		return model.FeatureVXLAN
	}
}
