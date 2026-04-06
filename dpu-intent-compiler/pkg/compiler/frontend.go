package compiler

import (
	"fmt"

	"github.com/smartnic-orchestrator/dpu-intent-compiler/pkg/intent"
	"github.com/smartnic-orchestrator/dpu-intent-compiler/pkg/ir"
)

// Frontend parses intents and emits IR graphs — one per target DPU.
type Frontend struct {
	// Registry maps node names to vendor+budget info.
	// In production this would query the capability registry service.
	Registry map[string]NodeInfo
}

type NodeInfo struct {
	Vendor ir.Vendor
	Budget ir.Budget
}

// CompileVPC decomposes a VPCIntent into per-node IR graphs.
func (f *Frontend) CompileVPC(vpc *intent.VPCIntent) ([]*ir.Graph, error) {
	if len(vpc.Spec.Placement.Nodes) == 0 {
		return nil, fmt.Errorf("VPCIntent %q has no placement nodes", vpc.Metadata.Name)
	}

	var graphs []*ir.Graph

	for _, nodeName := range vpc.Spec.Placement.Nodes {
		info, ok := f.Registry[nodeName]
		if !ok {
			return nil, fmt.Errorf("node %q not found in capability registry", nodeName)
		}

		g := &ir.Graph{
			GraphID:      fmt.Sprintf("vpc-%s-%s", vpc.Metadata.Name, nodeName),
			IntentID:     vpc.Metadata.Name,
			IntentType:   "VPCIntent",
			Generation:   1,
			TargetNode:   nodeName,
			TargetVendor: info.Vendor,
			Budget:       &info.Budget,
		}

		// 1. Port nodes — one VF per subnet on this DPU
		for i, sub := range vpc.Spec.Subnets {
			portID := fmt.Sprintf("port-%s-vf%d", nodeName, i)
			g.Nodes = append(g.Nodes, &ir.Node{
				NodeID: portID,
				Type:   ir.NodePort,
				Params: map[string]any{
					"port_type":  "HOST_VF",
					"vf_index":   i,
					"vlan_id":    sub.VlanID,
					"mtu":        vpc.Spec.OverlayMTU,
					"spoofcheck": true,
				},
				Cost:     ir.ResourceCost{VFCount: 1},
				Fallback: ir.FallbackHWOnly,
			})
		}

		// 2. VRF node
		vrfID := fmt.Sprintf("vrf-%s", vpc.Spec.VRFName)
		g.Nodes = append(g.Nodes, &ir.Node{
			NodeID: vrfID,
			Type:   ir.NodeVRF,
			Params: map[string]any{
				"vrf_name":   vpc.Spec.VRFName,
				"l3_vni":     vpc.Spec.VNI,
				"rd":         vpc.Spec.EVPN.RouteDistinguisher,
				"rt_import":  vpc.Spec.EVPN.RouteTargets,
				"rt_export":  vpc.Spec.EVPN.RouteTargets,
			},
			Cost:     ir.ResourceCost{VRFCount: 1, VNICount: 1},
			Fallback: ir.FallbackHWOnly,
		})

		// 3. BGP peer nodes (uplinks to leaf)
		for _, uplink := range []string{"p0_sf", "p1_sf"} {
			peerID := fmt.Sprintf("bgp-%s-%s", nodeName, uplink)
			g.Nodes = append(g.Nodes, &ir.Node{
				NodeID:       peerID,
				Type:         ir.NodeBGPPeer,
				Dependencies: []string{vrfID},
				Params: map[string]any{
					"peer_address":   "interface:" + uplink,
					"peer_group":     coalesce(vpc.Spec.BGPUnderlay.PeerGroup, "fabric"),
					"unnumbered":     vpc.Spec.BGPUnderlay.Unnumbered,
					"remote_as":      0, // external
					"afi_l2vpn_evpn": true,
					"bfd_enabled":    vpc.Spec.BGPUnderlay.BFD,
					"aspath_ignore":  vpc.Spec.BGPUnderlay.ASpathIgnore,
					"max_paths":      coalesceInt(vpc.Spec.BGPUnderlay.MaxPaths, 64),
				},
				Cost:     ir.ResourceCost{FlowEntries: 2},
				Fallback: ir.FallbackHWOnly,
			})
		}

		// 4. EVPN node
		evpnID := fmt.Sprintf("evpn-%s-l3vni%d", vpc.Metadata.Name, vpc.Spec.VNI)
		g.Nodes = append(g.Nodes, &ir.Node{
			NodeID:       evpnID,
			Type:         ir.NodeEVPN,
			Dependencies: []string{vrfID},
			Params: map[string]any{
				"vni":                vpc.Spec.VNI,
				"vni_type":          "L3_VNI",
				"vrf_ref":           vrfID,
				"rt_import":         vpc.Spec.EVPN.RouteTargets,
				"rt_export":         vpc.Spec.EVPN.RouteTargets,
				"rd":                vpc.Spec.EVPN.RouteDistinguisher,
				"advertise_default_gw": vpc.Spec.EVPN.AdvertiseDefaultGW,
			},
			Cost:     ir.ResourceCost{VNICount: 1},
			Fallback: ir.FallbackHWOnly,
		})

		// 5. Per-subnet: bridging + L2 VNI tunnel + forwarding + anycast GW
		for i, sub := range vpc.Spec.Subnets {
			l2vni := sub.L2VNI
			if l2vni == 0 {
				l2vni = vpc.Spec.VNI*10 + i + 1
			}

			// Bridge domain
			bridgeID := fmt.Sprintf("bridge-%s-vlan%d", vpc.Metadata.Name, sub.VlanID)
			g.Nodes = append(g.Nodes, &ir.Node{
				NodeID:       bridgeID,
				Type:         ir.NodeBridging,
				Dependencies: []string{vrfID},
				Params: map[string]any{
					"bridge_domain":      "br_default",
					"vlan_id":            sub.VlanID,
					"arp_suppress":       sub.ARPSuppression,
					"anycast_gateway_ip": sub.Gateway + "/24",
					"anycast_gateway_mac": anycastMAC(vpc),
				},
				Cost:     ir.ResourceCost{FlowEntries: 4},
				Fallback: ir.FallbackHWOnly,
			})

			// L2 VNI tunnel
			tunnelID := fmt.Sprintf("tunnel-l2vni%d", l2vni)
			g.Nodes = append(g.Nodes, &ir.Node{
				NodeID:       tunnelID,
				Type:         ir.NodeTunnel,
				Dependencies: []string{bridgeID, evpnID},
				Params: map[string]any{
					"tunnel_type":    "VXLAN",
					"vni":            l2vni,
					"vni_type":       "L2_VNI",
					"local_vtep_ip":  fmt.Sprintf("10.0.0.%d", nodeIndex(nodeName)+1),
					"udp_dst_port":   4789,
					"bridge_ref":     bridgeID,
				},
				Cost:     ir.ResourceCost{VNICount: 1, FlowEntries: 10},
				Fallback: ir.FallbackHWOnly,
			})

			// Forwarding entry for this subnet
			fwdID := fmt.Sprintf("fwd-%s", sub.CIDR)
			g.Nodes = append(g.Nodes, &ir.Node{
				NodeID:       fwdID,
				Type:         ir.NodeForwarding,
				Dependencies: []string{vrfID, tunnelID},
				Params: map[string]any{
					"prefix":  sub.CIDR,
					"vrf_ref": vrfID,
					"origin":  "CONNECTED",
					"gateway": sub.Gateway,
				},
				Cost:     ir.ResourceCost{FlowEntries: 1, TCamEntries: 1},
				Fallback: ir.FallbackHWOnly,
			})
		}

		// 6. L3 VNI tunnel (symmetric IRB)
		l3TunnelID := fmt.Sprintf("tunnel-l3vni%d", vpc.Spec.VNI)
		g.Nodes = append(g.Nodes, &ir.Node{
			NodeID:       l3TunnelID,
			Type:         ir.NodeTunnel,
			Dependencies: []string{vrfID, evpnID},
			Params: map[string]any{
				"tunnel_type":   "VXLAN",
				"vni":           vpc.Spec.VNI,
				"vni_type":      "L3_VNI",
				"local_vtep_ip": fmt.Sprintf("10.0.0.%d", nodeIndex(nodeName)+1),
				"udp_dst_port":  4789,
				"vrf_ref":       vrfID,
			},
			Cost:     ir.ResourceCost{VNICount: 1, FlowEntries: 10},
			Fallback: ir.FallbackHWOnly,
		})

		graphs = append(graphs, g)
	}

	return graphs, nil
}

// CompileSecurityPolicy decomposes a SecurityPolicyIntent into IR nodes
// and appends them to existing per-node graphs.
func (f *Frontend) CompileSecurityPolicy(pol *intent.SecurityPolicyIntent, graphs []*ir.Graph) error {
	for _, g := range graphs {
		// ACL nodes for each firewall rule
		for i, rule := range pol.Spec.Rules {
			aclID := fmt.Sprintf("acl-%s-rule%d", pol.Metadata.Name, i)
			deps := []string{}

			// If stateful, we need a CT node
			ctID := ""
			if rule.Stateful {
				ctID = fmt.Sprintf("ct-%s", pol.Metadata.Name)
				// Only add CT node once per policy per graph
				if !graphHasNode(g, ctID) {
					maxCT := uint64(1000000) // default
					if pol.Spec.ConnTrack != nil && pol.Spec.ConnTrack.MaxConnections > 0 {
						maxCT = pol.Spec.ConnTrack.MaxConnections
					}
					g.Nodes = append(g.Nodes, &ir.Node{
						NodeID: ctID,
						Type:   ir.NodeConnTrack,
						Params: map[string]any{
							"zone_id":              pol.Metadata.Name,
							"mode":                 "CT_STATEFUL",
							"timeout_established":  300,
							"timeout_new":          30,
							"max_entries":           maxCT,
						},
						Cost:     ir.ResourceCost{CTEntries: uint32(maxCT / 1000)},
						Fallback: ir.FallbackSoftware,
					})
				}
				deps = append(deps, ctID)
			}

			g.Nodes = append(g.Nodes, &ir.Node{
				NodeID:       aclID,
				Type:         ir.NodeACL,
				Dependencies: deps,
				Params: map[string]any{
					"acl_name":    pol.Metadata.Name,
					"priority":    rule.Priority,
					"direction":   rule.Direction,
					"protocol":    rule.Match.Protocol,
					"src_cidr":    rule.Match.SrcCIDR,
					"dst_cidr":    rule.Match.DstCIDR,
					"dst_port":    rule.Match.DstPort,
					"action":      rule.Action,
				},
				Cost:     ir.ResourceCost{ACLRules: 1, FlowEntries: 2, TCamEntries: 1},
				Fallback: ir.FallbackHWOnly,
			})
		}

		// Crypto node for IPsec
		if pol.Spec.Encryption != nil && pol.Spec.Encryption.IPsecEnabled {
			cryptoID := fmt.Sprintf("crypto-%s-ipsec", pol.Metadata.Name)
			g.Nodes = append(g.Nodes, &ir.Node{
				NodeID: cryptoID,
				Type:   ir.NodeCrypto,
				Params: map[string]any{
					"crypto_type": "IPSEC",
					"mode":        coalesce(pol.Spec.Encryption.IPsecMode, "transport"),
					"cipher":      coalesce(pol.Spec.Encryption.Cipher, "aes-gcm-256"),
				},
				Cost:     ir.ResourceCost{CryptoSAs: 2, FlowEntries: 4},
				Fallback: ir.FallbackSoftware,
			})
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func graphHasNode(g *ir.Graph, id string) bool {
	for _, n := range g.Nodes {
		if n.NodeID == id {
			return true
		}
	}
	return false
}

func anycastMAC(vpc *intent.VPCIntent) string {
	if vpc.Spec.AnycastGateway != nil && vpc.Spec.AnycastGateway.VirtualMAC != "" {
		return vpc.Spec.AnycastGateway.VirtualMAC
	}
	return "44:39:39:ff:00:01"
}

func nodeIndex(name string) int {
	// Simple hash for demo — production would use IPAM
	h := 0
	for _, c := range name {
		h = h*31 + int(c)
	}
	return (h % 254) + 1
}

func coalesce(a, b string) string {
	if a != "" { return a }
	return b
}

func coalesceInt(a, b int) int {
	if a != 0 { return a }
	return b
}
