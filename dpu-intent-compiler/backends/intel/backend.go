// Copyright 2026 SmartNIC Orchestration Platform
// Intel IPU Vendor Backend
//
// Translates IR graph nodes into Intel IPU API calls via two modes:
//
// Mode 1 (Runtime): P4Runtime gRPC WriteRequest messages to add/modify/delete
//   table entries in a pre-loaded P4 pipeline on the IPU's ICE engine.
//   Pipeline: IR → P4Runtime WriteRequest → gRPC to infrap4d on ACC → ICE tables
//
// Mode 2 (Deploy-time): When pipeline changes are needed, triggers the
//   three-stage compilation:
//   IR → P4-16 source → x86 Docker P4c → ACC tdi_pipeline_builder → P4Runtime load
//
// Key differences from NVIDIA and AMD:
//   - Standard P4Runtime gRPC (unlike AMD's custom gRPC)
//   - IDPF virtual function model (not standard SR-IOV representors)
//   - PSP encryption support (Google PSP protocol)
//   - Falcon reliable transport (proprietary RDMA alternative)
//   - Three-stage compilation pipeline with race window considerations

package intel

import (
	"context"
	"encoding/json"
	"fmt"

	pb "github.com/smartnic-orchestrator/dpu-intent-compiler/proto/capability"
	ir "github.com/smartnic-orchestrator/dpu-intent-compiler/proto/ir"
)

type IntelBackend struct {
	pb.UnimplementedVendorBackendServer
}

// P4 table names in the reference PNA pipeline
const (
	TableIPv4LPM      = "pipe.Ingress.ipv4_lpm"
	TableIPv6LPM      = "pipe.Ingress.ipv6_lpm"
	TableVXLANEncap   = "pipe.Ingress.vxlan_encap"
	TableVXLANDecap   = "pipe.Ingress.vxlan_decap"
	TableACLIngress   = "pipe.Ingress.acl_ingress"
	TableACLEgress    = "pipe.Egress.acl_egress"
	TableVRFClassify  = "pipe.Ingress.vrf_classify"
	TableNextHop      = "pipe.Ingress.nexthop"
	TableECMPGroup    = "pipe.Ingress.ecmp_group"
	TableECMPSelect   = "pipe.Ingress.ecmp_select"
	TableIPsecSA      = "pipe.Ingress.ipsec_sa_table"
	TableQoSMeter     = "pipe.Ingress.qos_meter"
	TableL2FDB        = "pipe.Ingress.l2_fdb"
	TableCTNew        = "pipe.Ingress.ct_new"
	TableCTEstablished = "pipe.Ingress.ct_established"
	TableNATSrc       = "pipe.Ingress.nat_src"
	TableNATDst       = "pipe.Ingress.nat_dst"
)

// P4Runtime action names
const (
	ActionForward       = "Ingress.forward"
	ActionDrop          = "Ingress.drop"
	ActionVXLANEncap    = "Ingress.do_vxlan_encap"
	ActionVXLANDecap    = "Ingress.do_vxlan_decap"
	ActionSetVRF        = "Ingress.set_vrf"
	ActionSetNextHop    = "Ingress.set_nexthop"
	ActionIPsecEncrypt  = "Ingress.ipsec_encrypt"
	ActionIPsecDecrypt  = "Ingress.ipsec_decrypt"
	ActionSetDSCP       = "Ingress.set_dscp"
	ActionPermit        = "Ingress.permit"
	ActionDeny          = "Ingress.deny"
	ActionNATRewrite    = "Ingress.nat_rewrite"
	ActionMirror        = "Ingress.mirror_packet"
)

func (b *IntelBackend) Compile(ctx context.Context, req *pb.CompileRequest) (*pb.CompileResponse, error) {
	resp := &pb.CompileResponse{
		PlanId: fmt.Sprintf("plan-intel-%s", req.Graph.GraphId),
	}

	sorted := topologicalSort(req.Graph.Nodes)
	seq := uint32(0)

	for _, node := range sorted {
		calls, fallback, err := b.compileNode(node, req.Graph, req.Capability)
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

func (b *IntelBackend) compileNode(node *ir.IRNode, graph *ir.IRGraph, cap *pb.DPUCapability) ([]*pb.VendorAPICall, bool, error) {
	switch node.Type {

	case ir.IRNodeType_VRF:
		p := node.GetVrf()
		return []*pb.VendorAPICall{
			p4rtWriteEntry(TableVRFClassify, "INSERT",
				map[string]interface{}{
					"match": map[string]interface{}{
						"hdr.ethernet.src_addr": "ternary", // ingress port classifier
					},
					"action":     ActionSetVRF,
					"action_params": map[string]interface{}{
						"vrf_id": p.TableId,
					},
					"priority": 100,
				}),
		}, false, nil

	case ir.IRNodeType_TUNNEL:
		p := node.GetTunnel()
		calls := []*pb.VendorAPICall{
			// Decap rule: match on VXLAN VNI, strip outer headers
			p4rtWriteEntry(TableVXLANDecap, "INSERT",
				map[string]interface{}{
					"match": map[string]interface{}{
						"hdr.vxlan.vni": p.Vni,
						"hdr.ipv4.dst_addr": p.LocalVtepIp,
					},
					"action": ActionVXLANDecap,
					"action_params": map[string]interface{}{
						"vrf_id": resolveVRFTableID(p.VrfRef, graph),
					},
				}),
		}
		// Encap entries per remote VTEP
		for _, remoteIP := range p.RemoteVtepIps {
			calls = append(calls,
				p4rtWriteEntry(TableVXLANEncap, "INSERT",
					map[string]interface{}{
						"match": map[string]interface{}{
							"meta.vrf_id":      resolveVRFTableID(p.VrfRef, graph),
							"hdr.ipv4.dst_addr": "lpm", // destination drives encap
						},
						"action": ActionVXLANEncap,
						"action_params": map[string]interface{}{
							"src_addr": p.LocalVtepIp,
							"dst_addr": remoteIP,
							"vni":      p.Vni,
							"udp_port": p.UdpDstPort,
						},
					}),
			)
		}
		return calls, false, nil

	case ir.IRNodeType_FORWARDING:
		p := node.GetForwarding()
		if p.Origin == ir.RouteOrigin_CONNECTED || p.Origin == ir.RouteOrigin_BGP {
			// BGP/connected routes handled by FRR running on ACC
			// FRR programs tables via infrap4d's Linux netlink integration
			return []*pb.VendorAPICall{
				frrOnACC(fmt.Sprintf("ip route %s %s vrf %s",
					p.Prefix.Cidr, p.NextHops[0].Address,
					resolveVRFName(p.VrfRef, graph))),
			}, false, nil
		}
		// Static route: direct P4Runtime table entry
		return []*pb.VendorAPICall{
			p4rtWriteEntry(TableIPv4LPM, "INSERT",
				map[string]interface{}{
					"match": map[string]interface{}{
						"hdr.ipv4.dst_addr": map[string]interface{}{
							"value":      p.Prefix.Cidr,
							"prefix_len": extractPrefixLen(p.Prefix.Cidr),
						},
						"meta.vrf_id": resolveVRFTableID(p.VrfRef, graph),
					},
					"action": ActionSetNextHop,
					"action_params": map[string]interface{}{
						"next_hop_ip": p.NextHops[0].Address,
						"egress_port": p.NextHops[0].Interface,
					},
				}),
		}, false, nil

	case ir.IRNodeType_ACL:
		p := node.GetAcl()
		table := TableACLIngress
		if p.Direction == ir.ACLDirection_EGRESS {
			table = TableACLEgress
		}
		action := ActionPermit
		if p.Action.Type == ir.ACLActionType_DENY {
			action = ActionDeny
		}

		match := map[string]interface{}{}
		if p.Match.SrcPrefix != nil && p.Match.SrcPrefix.Cidr != "" {
			match["hdr.ipv4.src_addr"] = map[string]interface{}{
				"value": p.Match.SrcPrefix.Cidr,
				"mask":  "ternary",
			}
		}
		if p.Match.DstPrefix != nil && p.Match.DstPrefix.Cidr != "" {
			match["hdr.ipv4.dst_addr"] = map[string]interface{}{
				"value": p.Match.DstPrefix.Cidr,
				"mask":  "ternary",
			}
		}
		if p.Match.Protocol != ir.IPProtocol_IP_PROTOCOL_ANY {
			match["hdr.ipv4.protocol"] = p.Match.Protocol
		}
		if p.Match.DstPort != nil && p.Match.DstPort.Start > 0 {
			match["hdr.tcp.dst_port"] = p.Match.DstPort.Start
		}

		return []*pb.VendorAPICall{
			p4rtWriteEntry(table, "INSERT",
				map[string]interface{}{
					"match":    match,
					"action":   action,
					"priority": p.Priority,
				}),
		}, false, nil

	case ir.IRNodeType_CONN_TRACK:
		p := node.GetConntrack()
		return []*pb.VendorAPICall{
			p4rtWriteEntry(TableCTNew, "INSERT",
				map[string]interface{}{
					"match": map[string]interface{}{
						"meta.ct_state": "new",
						"meta.vrf_id":   resolveVRFTableIDFromRef(p.BoundVrf, graph),
					},
					"action": "Ingress.ct_track_new",
					"action_params": map[string]interface{}{
						"zone_id":     p.ZoneId,
						"timeout_new": p.TimeoutNewSec,
						"timeout_est": p.TimeoutEstablishedSec,
					},
				}),
		}, false, nil

	case ir.IRNodeType_NAT:
		p := node.GetNat()
		table := TableNATSrc
		if p.NatType == ir.NATType_DNAT {
			table = TableNATDst
		}
		return []*pb.VendorAPICall{
			p4rtWriteEntry(table, "INSERT",
				map[string]interface{}{
					"match": map[string]interface{}{
						"hdr.ipv4.src_addr": cidrOrEmpty(p.OriginalPrefix),
						"meta.vrf_id":       resolveVRFTableIDFromRef(p.VrfRef, graph),
					},
					"action": ActionNATRewrite,
					"action_params": map[string]interface{}{
						"translated_addr": p.TranslatedAddress,
						"pat_enabled":     p.PatEnabled,
					},
				}),
		}, false, nil

	case ir.IRNodeType_CRYPTO:
		p := node.GetCrypto()
		if p.CryptoType == ir.CryptoType_PSP {
			// Intel-specific PSP (Google PSP protocol)
			return []*pb.VendorAPICall{
				p4rtWriteEntry(TableIPsecSA, "INSERT",
					map[string]interface{}{
						"match": map[string]interface{}{
							"hdr.ipv4.dst_addr": p.RemoteIp,
						},
						"action": "Ingress.psp_encrypt",
						"action_params": map[string]interface{}{
							"psp_version": p.PspVersion,
							"spi":         p.Spi,
						},
					}),
			}, false, nil
		}
		if p.CryptoType == ir.CryptoType_IPSEC {
			return []*pb.VendorAPICall{
				p4rtWriteEntry(TableIPsecSA, "INSERT",
					map[string]interface{}{
						"match": map[string]interface{}{
							"hdr.ipv4.dst_addr": p.RemoteIp,
							"meta.direction":    p.Direction.String(),
						},
						"action": ActionIPsecEncrypt,
						"action_params": map[string]interface{}{
							"spi":    p.Spi,
							"cipher": p.Cipher.String(),
						},
					}),
			}, false, nil
		}
		return nil, true, nil // fallback for unsupported crypto types

	case ir.IRNodeType_STORAGE:
		p := node.GetStorage()
		// NVMe-oF on Intel IPU uses hardware NVMe accelerator
		return []*pb.VendorAPICall{
			ipuStorageCmd("nvme_target_create", map[string]interface{}{
				"protocol":       p.Protocol.String(),
				"target_address": p.TargetAddress,
				"target_port":    p.TargetPort,
				"target_nqn":     p.TargetNqn,
				"namespace_id":   p.NamespaceId,
				"queue_depth":    p.QueueDepth,
				"io_queues":      p.IoQueues,
				"compression":    p.CompressionEnabled,
				"compression_algo": p.CompressionAlgo,
			}),
		}, false, nil

	case ir.IRNodeType_BGP_PEER:
		// BGP on Intel IPU runs via FRR on the ACC (Arm Compute Complex)
		p := node.GetBgpPeer()
		calls := []*pb.VendorAPICall{}
		if p.Unnumbered {
			calls = append(calls,
				frrOnACC(fmt.Sprintf("router bgp %d\n neighbor %s interface peer-group %s\n neighbor %s remote-as external",
					getASNForNode(graph.TargetNode),
					extractInterface(p.PeerAddress), p.PeerGroup,
					extractInterface(p.PeerAddress))),
			)
		}
		if p.AfiL2VpnEvpn {
			calls = append(calls,
				frrOnACC(fmt.Sprintf("router bgp %d\n address-family l2vpn evpn\n  neighbor %s activate",
					getASNForNode(graph.TargetNode), p.PeerGroup)),
			)
		}
		// CRITICAL: After FRR advertises routes, we must wait for infrap4d to
		// sync the routes to P4 tables before traffic can flow.
		// This closes the race window between FRR advertisement and P4 table readiness.
		calls = append(calls,
			waitForP4Sync("FRR route sync to P4 tables via infrap4d"),
		)
		return calls, false, nil

	case ir.IRNodeType_PORT:
		p := node.GetPort()
		if p.PortType == ir.PortType_HOST_VF {
			// Intel uses IDPF (Infrastructure Data Path Function) for VFs
			return []*pb.VendorAPICall{
				ipuCmd("idpf_vf_create", map[string]interface{}{
					"vf_index":    p.VfIndex,
					"mac_address": p.MacAddress,
					"mtu":         p.Mtu,
					"vlan_id":     p.VlanId,
					"spoofcheck":  p.Spoofcheck,
				}),
			}, false, nil
		}
		return nil, false, nil

	case ir.IRNodeType_EVPN, ir.IRNodeType_ECMP_GROUP:
		// Handled by FRR on ACC
		return nil, false, nil

	case ir.IRNodeType_BRIDGING:
		p := node.GetBridging()
		return []*pb.VendorAPICall{
			p4rtWriteEntry(TableL2FDB, "INSERT",
				map[string]interface{}{
					"match": map[string]interface{}{
						"hdr.ethernet.dst_addr": p.Mac.Address,
						"meta.bridge_domain":    p.BridgeDomain,
					},
					"action": ActionForward,
					"action_params": map[string]interface{}{
						"egress_port": p.EgressPort,
					},
				}),
		}, false, nil

	case ir.IRNodeType_QOS:
		p := node.GetQos()
		return []*pb.VendorAPICall{
			p4rtWriteEntry(TableQoSMeter, "INSERT",
				map[string]interface{}{
					"match": map[string]interface{}{
						"standard_metadata.ingress_port": p.BoundInterface,
					},
					"action": ActionSetDSCP,
					"action_params": map[string]interface{}{
						"dscp":          p.DscpValue,
						"rate_limit":    p.RateLimitBps,
						"burst_size":    p.BurstSizeBytes,
						"traffic_class": p.TrafficClass,
					},
				}),
		}, false, nil

	case ir.IRNodeType_TELEMETRY:
		p := node.GetTelemetry()
		if p.TelemetryType == ir.TelemetryType_PORT_MIRROR {
			return []*pb.VendorAPICall{
				p4rtWriteEntry(TableACLIngress, "INSERT",
					map[string]interface{}{
						"match": map[string]interface{}{
							"standard_metadata.ingress_port": p.MirrorSource,
						},
						"action":   ActionMirror,
						"priority": 1000,
						"action_params": map[string]interface{}{
							"mirror_session_id": 1,
							"mirror_port":       p.MirrorDestination,
						},
					}),
			}, false, nil
		}
		return nil, false, nil

	default:
		return nil, true, nil // fallback
	}
}

// ---------------------------------------------------------------------------
// P4 Pipeline Compilation (Mode 2 — deploy-time)
// ---------------------------------------------------------------------------

// CompileP4Pipeline triggers the three-stage compilation for a new or
// modified P4 program. This is called when the intent requires pipeline
// changes (new tables, new header definitions).
//
// Stage 1: x86 Docker container runs p4c compiler
// Stage 2: ACC (aarch64) runs tdi_pipeline_builder to produce binary
// Stage 3: P4Runtime SetForwardingPipelineConfig loads the binary
func (b *IntelBackend) CompileP4Pipeline(ctx context.Context, p4Source string, targetNode string) error {
	// Stage 1: Compile on x86
	// docker run --rm -v /p4src:/p4src intel-p4-tools:latest \
	//   p4c-pna-xxp --target pna --arch pna \
	//   -o /p4src/output/pipeline.pb.bin /p4src/pipeline.p4

	// Stage 2: Copy to ACC and run tdi_pipeline_builder
	// scp pipeline.pb.bin acc:/tmp/
	// ssh acc "tdi_pipeline_builder -p /tmp/pipeline.pb.bin -o /tmp/pipeline.pkg"

	// Stage 3: P4Runtime SetForwardingPipelineConfig
	// p4rt-ctl set-pipe br0 /tmp/pipeline.pkg /tmp/p4info.txt

	// Stage 4: Wait for pipeline load confirmation
	// p4rt-ctl get-pipe br0

	// Stage 5: Notify FRR to re-advertise routes (closes race window)
	// vtysh -c "clear bgp * soft out"

	return nil // stub
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func p4rtWriteEntry(table, updateType string, params map[string]interface{}) *pb.VendorAPICall {
	payload, _ := json.Marshal(map[string]interface{}{
		"table":       table,
		"update_type": updateType,
		"entity":      params,
	})
	return &pb.VendorAPICall{
		ApiMethod:      fmt.Sprintf("p4runtime:WriteRequest/%s", table),
		ApiPayload:     string(payload),
		Idempotent:     true,
		RollbackMethod: fmt.Sprintf("p4runtime:WriteRequest/%s:DELETE", table),
	}
}

func frrOnACC(config string) *pb.VendorAPICall {
	return &pb.VendorAPICall{
		ApiMethod:      "frr-on-acc:vtysh",
		ApiPayload:     config,
		Idempotent:     true,
		RollbackMethod: "",
	}
}

func waitForP4Sync(description string) *pb.VendorAPICall {
	return &pb.VendorAPICall{
		ApiMethod:      "p4runtime:WaitForSync",
		ApiPayload:     description,
		Idempotent:     true,
		RollbackMethod: "",
	}
}

func ipuCmd(method string, params map[string]interface{}) *pb.VendorAPICall {
	payload, _ := json.Marshal(params)
	return &pb.VendorAPICall{
		ApiMethod:  fmt.Sprintf("ipu-mgmt:%s", method),
		ApiPayload: string(payload),
		Idempotent: true,
	}
}

func ipuStorageCmd(method string, params map[string]interface{}) *pb.VendorAPICall {
	payload, _ := json.Marshal(params)
	return &pb.VendorAPICall{
		ApiMethod:  fmt.Sprintf("ipu-storage:%s", method),
		ApiPayload: string(payload),
		Idempotent: true,
	}
}

func resolveVRFTableID(vrfRef string, graph *ir.IRGraph) uint32 {
	for _, n := range graph.Nodes {
		if n.NodeId == vrfRef && n.Type == ir.IRNodeType_VRF {
			return n.GetVrf().TableId
		}
	}
	return 0
}

func resolveVRFTableIDFromRef(ref string, graph *ir.IRGraph) uint32 {
	return resolveVRFTableID(ref, graph)
}

func resolveVRFName(vrfRef string, graph *ir.IRGraph) string {
	for _, n := range graph.Nodes {
		if n.NodeId == vrfRef && n.Type == ir.IRNodeType_VRF {
			return n.GetVrf().VrfName
		}
	}
	return "default"
}

func extractPrefixLen(cidr string) int {
	for i := len(cidr) - 1; i >= 0; i-- {
		if cidr[i] == '/' {
			val := 0
			fmt.Sscanf(cidr[i+1:], "%d", &val)
			return val
		}
	}
	return 32
}

func extractInterface(peerAddr string) string {
	if len(peerAddr) > 10 && peerAddr[:10] == "interface:" {
		return peerAddr[10:]
	}
	return peerAddr
}

func getASNForNode(node string) uint32 { return 65100 }
func cidrOrEmpty(p *ir.IPPrefix) string {
	if p == nil { return "" }
	return p.Cidr
}
func topologicalSort(nodes []*ir.IRNode) []*ir.IRNode { return nodes }
