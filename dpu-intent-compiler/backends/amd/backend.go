// Copyright 2026 SmartNIC Orchestration Platform
// AMD Pensando Vendor Backend
//
// Translates IR graph nodes into AMD Pensando SSDK gRPC API calls.
// Unlike NVIDIA (which uses NVUE/FRR config), Pensando programs
// the P4 pipeline tables directly via custom gRPC APIs auto-generated
// from the P4 program definition.
//
// Key differences from NVIDIA:
//   - No intermediate FRR/nl2docad layer; tables programmed directly
//   - Custom gRPC (not standard P4Runtime)
//   - 64M connection tracking table (vs ~1M OVS-CT on NVIDIA)
//   - SONiC SAI available as alternative control plane
//   - Stateful P4+ processing (timers, inline packet gen)

package amd

import (
	"context"
	"encoding/json"
	"fmt"

	pb "github.com/smartnic-orchestrator/dpu-intent-compiler/proto/capability"
	ir "github.com/smartnic-orchestrator/dpu-intent-compiler/proto/ir"
)

type AMDBackend struct {
	pb.UnimplementedVendorBackendServer
}

// ---------------------------------------------------------------------------
// Compile: translate IR nodes to SSDK gRPC calls
// ---------------------------------------------------------------------------

func (b *AMDBackend) Compile(ctx context.Context, req *pb.CompileRequest) (*pb.CompileResponse, error) {
	resp := &pb.CompileResponse{
		PlanId: fmt.Sprintf("plan-amd-%s", req.Graph.GraphId),
	}

	sorted := topologicalSort(req.Graph.Nodes)
	seq := uint32(0)

	for _, node := range sorted {
		calls, fallback, err := b.compileNode(node, req.Graph, req.Options)
		if err != nil {
			return nil, fmt.Errorf("compile node %s: %w", node.NodeId, err)
		}
		if fallback {
			resp.FallbackNodes = append(resp.FallbackNodes, node.NodeId)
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

func (b *AMDBackend) compileNode(node *ir.IRNode, graph *ir.IRGraph, opts *pb.CompileOptions) ([]*pb.VendorAPICall, bool, error) {
	switch node.Type {

	case ir.IRNodeType_VRF:
		p := node.GetVrf()
		return []*pb.VendorAPICall{
			grpcCall("VrfService", "VrfCreate", map[string]interface{}{
				"vrf_id":   p.VrfName,
				"vni":      p.L3Vni,
				"table_id": p.TableId,
				"rd":       p.RouteDistinguisher,
				"rt_import": p.RouteTargetsImport,
				"rt_export": p.RouteTargetsExport,
			}, "VrfDelete"),
		}, false, nil

	case ir.IRNodeType_TUNNEL:
		p := node.GetTunnel()
		return []*pb.VendorAPICall{
			grpcCall("TunnelService", "TunnelCreate", map[string]interface{}{
				"type":           "VXLAN",
				"vni":            p.Vni,
				"local_vtep_ip":  p.LocalVtepIp,
				"remote_vtep_ips": p.RemoteVtepIps,
				"udp_dst_port":   p.UdpDstPort,
				"vni_type":       p.VniType.String(),
				"vrf_ref":        p.VrfRef,
			}, "TunnelDelete"),
		}, false, nil

	case ir.IRNodeType_FORWARDING:
		p := node.GetForwarding()
		nexthops := make([]map[string]interface{}, len(p.NextHops))
		for i, nh := range p.NextHops {
			nexthops[i] = map[string]interface{}{
				"address":   nh.Address,
				"interface": nh.Interface,
				"weight":    nh.Weight,
			}
		}
		return []*pb.VendorAPICall{
			grpcCall("RoutingService", "RouteAdd", map[string]interface{}{
				"prefix":    p.Prefix.Cidr,
				"vrf":       p.VrfRef,
				"nexthops":  nexthops,
				"origin":    p.Origin.String(),
				"admin_distance": p.AdminDistance,
			}, "RouteDelete"),
		}, false, nil

	case ir.IRNodeType_BRIDGING:
		p := node.GetBridging()
		return []*pb.VendorAPICall{
			grpcCall("L2Service", "BridgeDomainCreate", map[string]interface{}{
				"bridge_domain": p.BridgeDomain,
				"vlan_id":       p.VlanId,
			}, "BridgeDomainDelete"),
			grpcCall("L2Service", "MacEntryAdd", map[string]interface{}{
				"mac":           p.Mac.Address,
				"vlan_id":       p.VlanId,
				"bridge_domain": p.BridgeDomain,
				"egress_port":   p.EgressPort,
				"type":          p.EntryType.String(),
			}, "MacEntryDelete"),
		}, false, nil

	case ir.IRNodeType_ACL:
		p := node.GetAcl()
		return []*pb.VendorAPICall{
			grpcCall("SecurityService", "SecurityPolicyCreate", map[string]interface{}{
				"policy_name": p.AclName,
				"priority":    p.Priority,
				"direction":   p.Direction.String(),
				"match": map[string]interface{}{
					"src_prefix": cidrOrEmpty(p.Match.SrcPrefix),
					"dst_prefix": cidrOrEmpty(p.Match.DstPrefix),
					"protocol":   p.Match.Protocol,
					"src_port":   portRangeOrNil(p.Match.SrcPort),
					"dst_port":   portRangeOrNil(p.Match.DstPort),
				},
				"action": p.Action.Type.String(),
				"log":    p.Action.Log,
			}, "SecurityPolicyDelete"),
		}, false, nil

	case ir.IRNodeType_CONN_TRACK:
		// AMD Pensando's killer feature: 64M CT in P4 hardware
		p := node.GetConntrack()
		return []*pb.VendorAPICall{
			grpcCall("FlowService", "ConnTrackZoneCreate", map[string]interface{}{
				"zone_id":              p.ZoneId,
				"mode":                 p.Mode.String(),
				"timeout_established":  p.TimeoutEstablishedSec,
				"timeout_new":          p.TimeoutNewSec,
				"max_entries":          p.MaxEntries,
				"vrf":                  p.BoundVrf,
				"track_tcp_state":      p.TrackTcpState,
			}, "ConnTrackZoneDelete"),
		}, false, nil

	case ir.IRNodeType_NAT:
		p := node.GetNat()
		return []*pb.VendorAPICall{
			grpcCall("NatService", "NatRuleAdd", map[string]interface{}{
				"nat_type":             p.NatType.String(),
				"original_prefix":     cidrOrEmpty(p.OriginalPrefix),
				"translated_address":  p.TranslatedAddress,
				"translated_port":    portRangeOrNil(p.TranslatedPortRange),
				"vrf":                 p.VrfRef,
				"conntrack_zone":      p.ConntrackRef,
				"pat_enabled":         p.PatEnabled,
			}, "NatRuleDelete"),
		}, false, nil

	case ir.IRNodeType_CRYPTO:
		p := node.GetCrypto()
		if p.CryptoType == ir.CryptoType_IPSEC {
			return []*pb.VendorAPICall{
				grpcCall("CryptoService", "IpsecSaCreate", map[string]interface{}{
					"spi":        p.Spi,
					"local_ip":   p.LocalIp,
					"remote_ip":  p.RemoteIp,
					"cipher":     p.Cipher.String(),
					"direction":  p.Direction.String(),
					"mode":       p.Mode.String(),
					"anti_replay_window": p.AntiReplayWindow,
				}, "IpsecSaDelete"),
			}, false, nil
		}
		return nil, false, fmt.Errorf("crypto type %v not supported on AMD", p.CryptoType)

	case ir.IRNodeType_STORAGE:
		p := node.GetStorage()
		return []*pb.VendorAPICall{
			grpcCall("StorageService", "NvmeTargetCreate", map[string]interface{}{
				"protocol":       p.Protocol.String(),
				"target_address": p.TargetAddress,
				"target_port":    p.TargetPort,
				"target_nqn":     p.TargetNqn,
				"namespace_id":   p.NamespaceId,
				"queue_depth":    p.QueueDepth,
				"compression":    p.CompressionEnabled,
			}, "NvmeTargetDelete"),
		}, false, nil

	case ir.IRNodeType_BGP_PEER:
		// On AMD with SONiC: BGP is configured via SONiC CONFIG_DB
		p := node.GetBgpPeer()
		return []*pb.VendorAPICall{
			sonicCmd("BGP_NEIGHBOR", p.PeerAddress, map[string]interface{}{
				"asn":        p.RemoteAs,
				"peer_group": p.PeerGroup,
				"admin_status": "up",
			}, ""),
		}, false, nil

	case ir.IRNodeType_EVPN:
		p := node.GetEvpn()
		return []*pb.VendorAPICall{
			sonicCmd("VXLAN_TUNNEL_MAP", fmt.Sprintf("vtep|map_%d", p.Vni), map[string]interface{}{
				"vni":  p.Vni,
				"vlan": fmt.Sprintf("Vlan%d", p.Vni%4096),
			}, ""),
		}, false, nil

	case ir.IRNodeType_PORT:
		p := node.GetPort()
		if p.PortType == ir.PortType_HOST_VF {
			return []*pb.VendorAPICall{
				grpcCall("PortService", "HostIfCreate", map[string]interface{}{
					"type":        "VF",
					"vf_index":    p.VfIndex,
					"mac_address": p.MacAddress,
					"vlan_id":     p.VlanId,
					"mtu":         p.Mtu,
					"spoofcheck":  p.Spoofcheck,
				}, "HostIfDelete"),
			}, false, nil
		}
		return nil, false, nil

	case ir.IRNodeType_ECMP_GROUP:
		p := node.GetEcmpGroup()
		members := make([]map[string]interface{}, len(p.Members))
		for i, m := range p.Members {
			members[i] = map[string]interface{}{
				"nexthop":   m.NexthopAddress,
				"interface": m.EgressInterface,
				"weight":    m.Weight,
			}
		}
		return []*pb.VendorAPICall{
			grpcCall("RoutingService", "EcmpGroupCreate", map[string]interface{}{
				"group_name":       p.GroupName,
				"members":          members,
				"resilient_hashing": p.ResilientHashing,
			}, "EcmpGroupDelete"),
		}, false, nil

	case ir.IRNodeType_TELEMETRY:
		p := node.GetTelemetry()
		if p.TelemetryType == ir.TelemetryType_IPFIX_EXPORTER {
			// AMD can do inline IPFIX generation in P4
			return []*pb.VendorAPICall{
				grpcCall("TelemetryService", "IpfixExporterCreate", map[string]interface{}{
					"collector_address": p.CollectorAddress,
					"collector_port":    p.CollectorPort,
					"sampling_rate":     p.SamplingRate,
					"observed_fields":   p.ObservedFields,
				}, "IpfixExporterDelete"),
			}, false, nil
		}
		return nil, false, nil

	case ir.IRNodeType_QOS:
		p := node.GetQos()
		return []*pb.VendorAPICall{
			grpcCall("QosService", "PolicyCreate", map[string]interface{}{
				"policy_name":    p.PolicyName,
				"interface":      p.BoundInterface,
				"rate_limit_bps": p.RateLimitBps,
				"burst_bytes":    p.BurstSizeBytes,
				"dscp":           p.DscpValue,
				"traffic_class":  p.TrafficClass,
			}, "PolicyDelete"),
		}, false, nil

	default:
		return nil, false, fmt.Errorf("unhandled IR node type: %v", node.Type)
	}
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func grpcCall(service, method string, params map[string]interface{}, rollbackMethod string) *pb.VendorAPICall {
	payload, _ := json.Marshal(params)
	return &pb.VendorAPICall{
		ApiMethod:      fmt.Sprintf("grpc://%s/%s", service, method),
		ApiPayload:     string(payload),
		Idempotent:     true,
		RollbackMethod: fmt.Sprintf("grpc://%s/%s", service, rollbackMethod),
	}
}

func sonicCmd(table, key string, values map[string]interface{}, rollback string) *pb.VendorAPICall {
	payload, _ := json.Marshal(map[string]interface{}{
		"table":  table,
		"key":    key,
		"values": values,
	})
	return &pb.VendorAPICall{
		ApiMethod:      fmt.Sprintf("sonic-config-db:%s|%s", table, key),
		ApiPayload:     string(payload),
		Idempotent:     true,
		RollbackMethod: rollback,
	}
}

func cidrOrEmpty(prefix *ir.IPPrefix) string {
	if prefix == nil {
		return ""
	}
	return prefix.Cidr
}

func portRangeOrNil(pr *ir.PortRange) interface{} {
	if pr == nil || pr.Start == 0 {
		return nil
	}
	if pr.End == 0 {
		return pr.Start
	}
	return fmt.Sprintf("%d-%d", pr.Start, pr.End)
}

func topologicalSort(nodes []*ir.IRNode) []*ir.IRNode {
	return nodes // stub
}
