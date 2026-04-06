// Copyright 2026 SmartNIC Orchestration Platform
// NVIDIA BlueField Vendor Backend
//
// Translates IR graph nodes into NVIDIA-specific API calls:
//   - NVUE CLI commands (via NVUE REST API on port 8765)
//   - FRR configuration (via vtysh or FRR management socket)
//   - DPF DPUServiceConfiguration CRDs (via Kubernetes API)
//   - bf.cfg parameters (for SFC/VF setup during BFB installation)
//
// The backend NEVER calls DOCA Flow API directly. nl2docad handles the
// final translation from kernel/FRR state to eSwitch hardware tables.
// Our abstraction boundary is: IR → NVUE/FRR config → HBN container.

package nvidia

import (
	"context"
	"fmt"
	"strings"

	pb "github.com/smartnic-orchestrator/dpu-intent-compiler/proto/capability"
	ir "github.com/smartnic-orchestrator/dpu-intent-compiler/proto/ir"
)

// NVIDIABackend implements the VendorBackend gRPC service for BlueField DPUs.
type NVIDIABackend struct {
	pb.UnimplementedVendorBackendServer
}

// ---------------------------------------------------------------------------
// Validate: check that all IR nodes can be realized on BlueField
// ---------------------------------------------------------------------------

func (b *NVIDIABackend) Validate(ctx context.Context, req *pb.ValidateRequest) (*pb.ValidateResponse, error) {
	resp := &pb.ValidateResponse{Valid: true}
	cap := req.Capability

	for _, node := range req.Graph.Nodes {
		switch node.Type {
		case ir.IRNodeType_VRF:
			if used := countNodesByType(req.Graph, ir.IRNodeType_VRF); used > int(cap.Budget.MaxVrfs) {
				resp.Valid = false
				resp.Errors = append(resp.Errors, &pb.ValidationError{
					NodeId:     node.NodeId,
					Code:       "E_NVIDIA_VRF_LIMIT",
					Message:    fmt.Sprintf("VRF count %d exceeds BlueField limit %d", used, cap.Budget.MaxVrfs),
					Suggestion: "Reduce tenant count or use VRF sharing",
				})
			}

		case ir.IRNodeType_TUNNEL:
			tp := node.GetTunnel()
			if tp.TunnelType == ir.TunnelType_GENEVE {
				resp.Warnings = append(resp.Warnings, &pb.ValidationWarning{
					NodeId:  node.NodeId,
					Code:    "W_NVIDIA_GENEVE_LIMITED",
					Message: "Geneve support is limited on BF-3; VXLAN recommended",
				})
			}

		case ir.IRNodeType_BRIDGING:
			bp := node.GetBridging()
			if bp.EntryType == ir.BridgingEntryType_DYNAMIC {
				resp.Warnings = append(resp.Warnings, &pb.ValidationWarning{
					NodeId:  node.NodeId,
					Code:    "W_NVIDIA_MAC_LEARN_SW",
					Message: "MAC learning is software-only on BlueField; may affect L2 perf",
				})
			}

		case ir.IRNodeType_NAT:
			// NAT is supported via OVS-CT but scale is limited
			np := node.GetNat()
			if np.PatEnabled {
				if cap.Budget.MaxNatEntries > 0 && node.ResourceCost.NatEntries > cap.Budget.MaxNatEntries {
					resp.Valid = false
					resp.Errors = append(resp.Errors, &pb.ValidationError{
						NodeId:  node.NodeId,
						Code:    "E_NVIDIA_NAT_LIMIT",
						Message: "PAT entry count exceeds OVS-CT NAT limit",
					})
				}
			}

		case ir.IRNodeType_STORAGE:
			if !cap.Features.SnapStorage {
				resp.Warnings = append(resp.Warnings, &pb.ValidationWarning{
					NodeId:  node.NodeId,
					Code:    "W_NVIDIA_SNAP_REQUIRED",
					Message: "NVMe-oF requires SNAP service; ensure it is deployed alongside HBN",
				})
			}
		}
	}

	return resp, nil
}

// ---------------------------------------------------------------------------
// Compile: translate IR graph into NVUE/FRR API call sequence
// ---------------------------------------------------------------------------

func (b *NVIDIABackend) Compile(ctx context.Context, req *pb.CompileRequest) (*pb.CompileResponse, error) {
	resp := &pb.CompileResponse{
		PlanId: generatePlanID(req.Graph.GraphId),
	}

	// Topological sort of IR nodes by dependencies
	sorted := topologicalSort(req.Graph.Nodes)

	seq := uint32(0)
	for _, node := range sorted {
		calls, err := b.compileNode(node, req.Graph, req.Capability)
		if err != nil {
			return nil, fmt.Errorf("compile node %s: %w", node.NodeId, err)
		}

		for _, call := range calls {
			call.Sequence = seq
			call.IrNodeId = node.NodeId
			resp.ApiCalls = append(resp.ApiCalls, call)
			seq++
		}
	}

	return resp, nil
}

func (b *NVIDIABackend) compileNode(node *ir.IRNode, graph *ir.IRGraph, cap *pb.DPUCapability) ([]*pb.VendorAPICall, error) {
	switch node.Type {

	// ---- VRF ----
	case ir.IRNodeType_VRF:
		p := node.GetVrf()
		return []*pb.VendorAPICall{
			nvueCmd(fmt.Sprintf("nv set vrf %s vrf-table auto", p.VrfName),
				fmt.Sprintf("nv unset vrf %s", p.VrfName)),
			nvueCmd(fmt.Sprintf("nv set vrf %s router bgp autonomous-system %d",
				p.VrfName, getASNForNode(graph.TargetNode)),
				""),
			nvueCmd(fmt.Sprintf("nv set vrf %s router bgp enable on", p.VrfName), ""),
		}, nil

	// ---- Tunnel (VXLAN) ----
	case ir.IRNodeType_TUNNEL:
		p := node.GetTunnel()
		calls := []*pb.VendorAPICall{
			nvueCmd(fmt.Sprintf("nv set nve vxlan source.address %s", p.LocalVtepIp),
				"nv unset nve vxlan source.address"),
		}
		if p.VniType == ir.VNIType_L2_VNI {
			calls = append(calls,
				nvueCmd(fmt.Sprintf("nv set bridge domain br_default vlan %d vni %d",
					getVLANForVNI(p.Vni, graph), p.Vni),
					fmt.Sprintf("nv unset bridge domain br_default vlan %d vni",
						getVLANForVNI(p.Vni, graph))),
			)
		} else if p.VniType == ir.VNIType_L3_VNI {
			vrfName := resolveVRFName(p.VrfRef, graph)
			calls = append(calls,
				nvueCmd(fmt.Sprintf("nv set vrf %s evpn vni %d", vrfName, p.Vni),
					fmt.Sprintf("nv unset vrf %s evpn vni", vrfName)),
			)
		}
		return calls, nil

	// ---- Forwarding (L3 route) ----
	case ir.IRNodeType_FORWARDING:
		p := node.GetForwarding()
		vrfName := resolveVRFName(p.VrfRef, graph)
		switch p.Origin {
		case ir.RouteOrigin_CONNECTED:
			return []*pb.VendorAPICall{
				frrCmd(fmt.Sprintf("router bgp %d vrf %s\n address-family ipv4 unicast\n  redistribute connected",
					getASNForNode(graph.TargetNode), vrfName),
					""),
			}, nil
		case ir.RouteOrigin_STATIC:
			return []*pb.VendorAPICall{
				nvueCmd(fmt.Sprintf("nv set vrf %s router static %s via %s",
					vrfName, p.Prefix.Cidr, p.NextHops[0].Address),
					fmt.Sprintf("nv unset vrf %s router static %s",
						vrfName, p.Prefix.Cidr)),
			}, nil
		default:
			// BGP-learned routes are handled by FRR automatically
			return nil, nil
		}

	// ---- Bridging ----
	case ir.IRNodeType_BRIDGING:
		p := node.GetBridging()
		calls := []*pb.VendorAPICall{
			nvueCmd(fmt.Sprintf("nv set bridge domain br_default vlan %d", p.VlanId),
				fmt.Sprintf("nv unset bridge domain br_default vlan %d", p.VlanId)),
		}
		if p.AnticastGatewayIp != "" {
			calls = append(calls,
				nvueCmd(fmt.Sprintf("nv set interface vlan%d ip address %s",
					p.VlanId, p.AnticastGatewayIp), ""),
				nvueCmd(fmt.Sprintf("nv set interface vlan%d ip address-virtual %s %s",
					p.VlanId, p.AnticastGatewayMac, p.AnticastGatewayIp), ""),
			)
		}
		if p.ArpSuppress {
			calls = append(calls,
				nvueCmd(fmt.Sprintf("nv set interface vlan%d ip arp-suppress on", p.VlanId), ""),
			)
		}
		return calls, nil

	// ---- ACL ----
	case ir.IRNodeType_ACL:
		p := node.GetAcl()
		matchStr := buildNVUEMatchString(p.Match)
		actionStr := "permit"
		if p.Action.Type == ir.ACLActionType_DENY {
			actionStr = "deny"
		}
		return []*pb.VendorAPICall{
			nvueCmd(fmt.Sprintf("nv set acl %s rule %d match %s",
				p.AclName, p.Priority, matchStr),
				fmt.Sprintf("nv unset acl %s rule %d", p.AclName, p.Priority)),
			nvueCmd(fmt.Sprintf("nv set acl %s rule %d action %s",
				p.AclName, p.Priority, actionStr), ""),
			nvueCmd(fmt.Sprintf("nv set interface %s acl %s %s",
				p.BoundInterface, p.AclName, directionToNVUE(p.Direction)), ""),
		}, nil

	// ---- Connection Tracking ----
	case ir.IRNodeType_CONN_TRACK:
		// CT is handled by OVS-DOCA automatically when using OVN
		// We emit OVS-CT zone configuration
		p := node.GetConntrack()
		return []*pb.VendorAPICall{
			ovsCmd(fmt.Sprintf("ovs-ofctl add-flow br-int \"table=0,ct_state=-trk,action=ct(zone=%s,table=1)\"",
				p.ZoneId),
				fmt.Sprintf("ovs-ofctl del-flows br-int \"table=0,ct_state=-trk\"")),
		}, nil

	// ---- NAT ----
	case ir.IRNodeType_NAT:
		p := node.GetNat()
		natType := "snat"
		if p.NatType == ir.NATType_DNAT {
			natType = "dnat"
		}
		return []*pb.VendorAPICall{
			ovsCmd(fmt.Sprintf("ovs-ofctl add-flow br-int \"table=1,ct_state=+trk+new,action=ct(commit,%s(ip=%s))\"",
				natType, p.TranslatedAddress), ""),
		}, nil

	// ---- Crypto (IPsec) ----
	case ir.IRNodeType_CRYPTO:
		p := node.GetCrypto()
		if p.CryptoType == ir.CryptoType_IPSEC {
			return []*pb.VendorAPICall{
				nvueCmd(fmt.Sprintf("nv set interface %s-ipsec type ipsec",
					p.LocalIp), ""),
				nvueCmd(fmt.Sprintf("nv set interface %s-ipsec ipsec peer %s",
					p.LocalIp, p.RemoteIp), ""),
				nvueCmd(fmt.Sprintf("nv set interface %s-ipsec ipsec encryption %s",
					p.LocalIp, cipherToNVUE(p.Cipher)), ""),
			}, nil
		}
		return nil, fmt.Errorf("unsupported crypto type %v on NVIDIA backend", p.CryptoType)

	// ---- EVPN ----
	case ir.IRNodeType_EVPN:
		p := node.GetEvpn()
		calls := []*pb.VendorAPICall{
			nvueCmd("nv set evpn enable on", ""),
		}
		for _, rt := range p.RouteTargetsImport {
			calls = append(calls,
				frrCmd(fmt.Sprintf("router bgp %d\n address-family l2vpn evpn\n  route-target import %s",
					getASNForNode(graph.TargetNode), rt), ""),
			)
		}
		if p.AdvertiseDefaultGw {
			calls = append(calls,
				nvueCmd("nv set evpn route-advertise default-gateway on", ""),
			)
		}
		return calls, nil

	// ---- BGP Peer ----
	case ir.IRNodeType_BGP_PEER:
		p := node.GetBgpPeer()
		calls := []*pb.VendorAPICall{}
		if p.Unnumbered {
			iface := strings.TrimPrefix(p.PeerAddress, "interface:")
			calls = append(calls,
				nvueCmd(fmt.Sprintf("nv set vrf default router bgp neighbor %s peer-group %s",
					iface, p.PeerGroup), ""),
				nvueCmd(fmt.Sprintf("nv set vrf default router bgp neighbor %s type unnumbered",
					iface), ""),
				nvueCmd(fmt.Sprintf("nv set vrf default router bgp peer-group %s remote-as external",
					p.PeerGroup), ""),
			)
		} else {
			calls = append(calls,
				nvueCmd(fmt.Sprintf("nv set vrf default router bgp neighbor %s remote-as %d",
					p.PeerAddress, p.RemoteAs), ""),
			)
		}
		if p.BfdEnabled {
			calls = append(calls,
				nvueCmd(fmt.Sprintf("nv set vrf default router bgp neighbor %s bfd enable on",
					peerRef(p)), ""),
			)
		}
		if p.AfiL2VpnEvpn {
			calls = append(calls,
				nvueCmd(fmt.Sprintf("nv set vrf default router bgp address-family l2vpn-evpn enable on"), ""),
				nvueCmd(fmt.Sprintf("nv set vrf default router bgp peer-group %s address-family l2vpn-evpn enable on",
					p.PeerGroup), ""),
			)
		}
		if p.AspathIgnore {
			calls = append(calls,
				nvueCmd("nv set vrf default router bgp path-selection multipath aspath-ignore on", ""),
			)
		}
		return calls, nil

	// ---- Port (VF/SF) ----
	case ir.IRNodeType_PORT:
		p := node.GetPort()
		calls := []*pb.VendorAPICall{}
		if p.PortType == ir.PortType_HOST_VF {
			// VF creation is done via bf.cfg during BFB install
			// At runtime, we configure the representor in OVS bridge
			calls = append(calls,
				ovsCmd(fmt.Sprintf("ovs-vsctl add-port %s pf0vf%d",
					p.SfcBridge, p.VfIndex),
					fmt.Sprintf("ovs-vsctl del-port pf0vf%d", p.VfIndex)),
			)
			if p.Spoofcheck {
				calls = append(calls,
					shellCmd(fmt.Sprintf("ip link set dev pf0 vf %d spoofchk on", p.VfIndex), ""),
				)
			}
		}
		return calls, nil

	// ---- ECMP Group ----
	case ir.IRNodeType_ECMP_GROUP:
		// ECMP is handled automatically by FRR multipath + nl2docad
		// No explicit programming needed; FRR advertises equal-cost paths
		// and nl2docad programs ECMP groups into eSwitch
		return nil, nil

	// ---- Telemetry ----
	case ir.IRNodeType_TELEMETRY:
		p := node.GetTelemetry()
		if p.TelemetryType == ir.TelemetryType_PORT_MIRROR {
			return []*pb.VendorAPICall{
				ovsCmd(fmt.Sprintf("ovs-vsctl -- set Bridge br-int mirrors=@m -- "+
					"--id=@src get Port %s -- --id=@dst get Port %s -- "+
					"--id=@m create Mirror name=%s select-src-port=@src output-port=@dst",
					p.MirrorSource, p.MirrorDestination, "mirror-"+p.MirrorSource), ""),
			}, nil
		}
		// IPFIX/sFlow via DTS (DOCA Telemetry Service)
		return nil, nil

	// ---- QoS ----
	case ir.IRNodeType_QOS:
		p := node.GetQos()
		return []*pb.VendorAPICall{
			nvueCmd(fmt.Sprintf("nv set qos egress-shaper %s max-rate %d",
				p.PolicyName, p.RateLimitBps), ""),
			nvueCmd(fmt.Sprintf("nv set interface %s qos egress-shaper %s",
				p.BoundInterface, p.PolicyName), ""),
		}, nil

	// ---- Storage ----
	case ir.IRNodeType_STORAGE:
		// Storage is handled by SNAP service, not HBN
		// We emit DPF DPUServiceConfiguration for SNAP
		p := node.GetStorage()
		return []*pb.VendorAPICall{
			dpfCmd("snap-storage", fmt.Sprintf(`{
				"protocol": "%s",
				"target_address": "%s",
				"target_port": %d,
				"target_nqn": "%s",
				"namespace_id": %d
			}`, p.Protocol, p.TargetAddress, p.TargetPort, p.TargetNqn, p.NamespaceId), ""),
		}, nil

	default:
		return nil, fmt.Errorf("unhandled IR node type: %v", node.Type)
	}
}

// ---------------------------------------------------------------------------
// DPF CRD Generation — wraps NVUE config into DPUServiceConfiguration
// ---------------------------------------------------------------------------

// GenerateDPFManifest produces a complete DPUServiceConfiguration CRD
// that DPF deploys to the HBN container on the target DPU.
func GenerateDPFManifest(graph *ir.IRGraph, apiCalls []*pb.VendorAPICall) string {
	// Collect all NVUE commands into startupYAML
	var nvueCmds []string
	var frrCmds []string

	for _, call := range apiCalls {
		switch {
		case strings.HasPrefix(call.ApiMethod, "nv "):
			nvueCmds = append(nvueCmds, call.ApiMethod)
		case strings.HasPrefix(call.ApiMethod, "frr:"):
			frrCmds = append(frrCmds, strings.TrimPrefix(call.ApiMethod, "frr:"))
		}
	}

	// Build DPF CRD YAML
	return fmt.Sprintf(`apiVersion: svc.dpu.nvidia.com/v1alpha1
kind: DPUServiceConfiguration
metadata:
  name: intent-%s
  namespace: dpf-operator-system
spec:
  deploymentServiceName: "doca-hbn"
  serviceConfiguration:
    serviceDaemonSet:
      annotations:
        intent-compiler.io/graph-id: "%s"
        intent-compiler.io/intent-id: "%s"
    helmChart:
      values:
        configuration:
          perDPUValuesYAML: |
            - hostnamePattern: "%s"
              values:
                bgp_autonomous_system: %d
          startupYAMLJ2: |
            - header:
                model: bluefield
                rev: "1.0"
              set:
%s`,
		graph.GraphId,
		graph.GraphId,
		graph.IntentId,
		graph.TargetNode+"*",
		getASNForNode(graph.TargetNode),
		indentNVUECmds(nvueCmds, 16),
	)
}

// ---------------------------------------------------------------------------
// Helper functions
// ---------------------------------------------------------------------------

func nvueCmd(cmd, rollback string) *pb.VendorAPICall {
	return &pb.VendorAPICall{
		ApiMethod:       cmd,
		ApiPayload:      "",
		Idempotent:      true,
		RollbackMethod:  rollback,
	}
}

func frrCmd(cmd, rollback string) *pb.VendorAPICall {
	return &pb.VendorAPICall{
		ApiMethod:       "frr:" + cmd,
		ApiPayload:      "",
		Idempotent:      true,
		RollbackMethod:  rollback,
	}
}

func ovsCmd(cmd, rollback string) *pb.VendorAPICall {
	return &pb.VendorAPICall{
		ApiMethod:       "ovs:" + cmd,
		ApiPayload:      "",
		Idempotent:      false,
		RollbackMethod:  rollback,
	}
}

func shellCmd(cmd, rollback string) *pb.VendorAPICall {
	return &pb.VendorAPICall{
		ApiMethod:       "shell:" + cmd,
		ApiPayload:      "",
		Idempotent:      true,
		RollbackMethod:  rollback,
	}
}

func dpfCmd(service, payload, rollback string) *pb.VendorAPICall {
	return &pb.VendorAPICall{
		ApiMethod:       "dpf:" + service,
		ApiPayload:      payload,
		Idempotent:      true,
		RollbackMethod:  rollback,
	}
}

func directionToNVUE(dir ir.ACLDirection) string {
	switch dir {
	case ir.ACLDirection_INGRESS:
		return "inbound"
	case ir.ACLDirection_EGRESS:
		return "outbound"
	default:
		return "inbound"
	}
}

func cipherToNVUE(cipher ir.CipherSuite) string {
	switch cipher {
	case ir.CipherSuite_AES_GCM_128:
		return "aes-gcm-128"
	case ir.CipherSuite_AES_GCM_256:
		return "aes-gcm-256"
	default:
		return "aes-gcm-256"
	}
}

func buildNVUEMatchString(match *ir.ACLMatch) string {
	var parts []string
	if match.SrcPrefix != nil && match.SrcPrefix.Cidr != "" {
		parts = append(parts, fmt.Sprintf("ip.src %s", match.SrcPrefix.Cidr))
	}
	if match.DstPrefix != nil && match.DstPrefix.Cidr != "" {
		parts = append(parts, fmt.Sprintf("ip.dst %s", match.DstPrefix.Cidr))
	}
	if match.Protocol != ir.IPProtocol_IP_PROTOCOL_ANY {
		parts = append(parts, fmt.Sprintf("ip.protocol %d", match.Protocol))
	}
	if match.DstPort != nil && match.DstPort.Start > 0 {
		parts = append(parts, fmt.Sprintf("ip.dst-port %d", match.DstPort.Start))
	}
	return strings.Join(parts, " ")
}

// Stub functions — would be implemented with actual logic
func countNodesByType(graph *ir.IRGraph, t ir.IRNodeType) int {
	count := 0
	for _, n := range graph.Nodes {
		if n.Type == t {
			count++
		}
	}
	return count
}

func topologicalSort(nodes []*ir.IRNode) []*ir.IRNode {
	// Kahn's algorithm — omitted for brevity, returns dependency-ordered nodes
	return nodes
}

func generatePlanID(graphID string) string {
	return fmt.Sprintf("plan-%s", graphID)
}

func getASNForNode(node string) uint32 {
	// In production: query IPAM/ASN pool for this node's assigned ASN
	return 65100
}

func getVLANForVNI(vni uint32, graph *ir.IRGraph) uint32 {
	// Look up VLAN mapping from bridging nodes in the graph
	return vni % 4096
}

func resolveVRFName(vrfRef string, graph *ir.IRGraph) string {
	for _, n := range graph.Nodes {
		if n.NodeId == vrfRef && n.Type == ir.IRNodeType_VRF {
			return n.GetVrf().VrfName
		}
	}
	return "default"
}

func peerRef(p *ir.BGPPeerParams) string {
	if p.Unnumbered {
		return strings.TrimPrefix(p.PeerAddress, "interface:")
	}
	return p.PeerAddress
}

func indentNVUECmds(cmds []string, spaces int) string {
	indent := strings.Repeat(" ", spaces)
	var lines []string
	for _, cmd := range cmds {
		lines = append(lines, indent+"- "+cmd)
	}
	return strings.Join(lines, "\n")
}
