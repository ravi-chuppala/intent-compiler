package compiler

import (
	"fmt"
	"strings"

	"github.com/smartnic-orchestrator/dpu-intent-compiler/pkg/ir"
)

// Backend interface that each vendor codegen implements.
type Backend interface {
	Name() string
	Compile(g *ir.Graph) (*ir.Plan, error)
}

// SelectBackend returns the appropriate backend for a vendor.
func SelectBackend(vendor ir.Vendor) Backend {
	switch vendor {
	case ir.VendorNVIDIA:
		return &NVIDIACodegen{}
	case ir.VendorAMD:
		return &AMDCodegen{}
	case ir.VendorIntel:
		return &IntelCodegen{}
	case ir.VendorBroadcom:
		return &BroadcomCodegen{}
	default:
		return nil
	}
}

// ===========================================================================
// NVIDIA Backend
// ===========================================================================

type NVIDIACodegen struct{}

func (b *NVIDIACodegen) Name() string { return "nvidia-bluefield" }

func (b *NVIDIACodegen) Compile(g *ir.Graph) (*ir.Plan, error) {
	sorted, err := TopologicalSort(g.Nodes)
	if err != nil {
		return nil, err
	}

	plan := &ir.Plan{
		PlanID:       fmt.Sprintf("plan-nvidia-%s", g.GraphID),
		GraphID:      g.GraphID,
		TargetNode:   g.TargetNode,
		TargetVendor: ir.VendorNVIDIA,
	}

	seq := uint32(0)
	for _, n := range sorted {
		calls := b.compileNode(n, g)
		for _, c := range calls {
			c.Sequence = seq
			c.IRNodeID = n.NodeID
			plan.APICalls = append(plan.APICalls, c)
			seq++
		}
	}
	return plan, nil
}

func (b *NVIDIACodegen) compileNode(n *ir.Node, g *ir.Graph) []ir.APICall {
	switch n.Type {
	case ir.NodeVRF:
		name := n.ParamStr("vrf_name")
		return []ir.APICall{
			{Method: fmt.Sprintf("nv set vrf %s vrf-table auto", name), Idempotent: true,
				RollbackMethod: fmt.Sprintf("nv unset vrf %s", name)},
			{Method: fmt.Sprintf("nv set vrf %s evpn vni %d", name, n.ParamInt("l3_vni")), Idempotent: true},
		}

	case ir.NodeTunnel:
		vtep := n.ParamStr("local_vtep_ip")
		vni := n.ParamInt("vni")
		vniType := n.ParamStr("vni_type")
		calls := []ir.APICall{
			{Method: fmt.Sprintf("nv set nve vxlan source.address %s", vtep), Idempotent: true},
		}
		if vniType == "L2_VNI" {
			calls = append(calls, ir.APICall{
				Method: fmt.Sprintf("nv set bridge domain br_default vlan %d vni %d", vni%4096, vni),
				Idempotent: true,
			})
		}
		return calls

	case ir.NodeBridging:
		vlan := n.ParamInt("vlan_id")
		gw := n.ParamStr("anycast_gateway_ip")
		mac := n.ParamStr("anycast_gateway_mac")
		calls := []ir.APICall{
			{Method: fmt.Sprintf("nv set bridge domain br_default vlan %d", vlan), Idempotent: true},
		}
		if gw != "" {
			calls = append(calls,
				ir.APICall{Method: fmt.Sprintf("nv set interface vlan%d ip address %s", vlan, gw), Idempotent: true},
				ir.APICall{Method: fmt.Sprintf("nv set interface vlan%d ip address-virtual %s %s", vlan, mac, gw), Idempotent: true},
			)
		}
		if n.ParamBool("arp_suppress") {
			calls = append(calls, ir.APICall{
				Method: fmt.Sprintf("nv set interface vlan%d ip arp-suppress on", vlan), Idempotent: true,
			})
		}
		return calls

	case ir.NodeForwarding:
		return []ir.APICall{
			{Method: fmt.Sprintf("# FRR: redistribute connected in vrf %s (covers %s)",
				n.ParamStr("vrf_ref"), n.ParamStr("prefix")), Idempotent: true},
		}

	case ir.NodeACL:
		action := "permit"
		if n.ParamStr("action") == "deny" {
			action = "deny"
		}
		return []ir.APICall{
			{Method: fmt.Sprintf("nv set acl %s rule %d action %s",
				n.ParamStr("acl_name"), n.ParamInt("priority"), action), Idempotent: true},
		}

	case ir.NodeConnTrack:
		return []ir.APICall{
			{Method: fmt.Sprintf("# OVS-CT zone %s (max %d entries)",
				n.ParamStr("zone_id"), n.ParamInt("max_entries")), Idempotent: true},
		}

	case ir.NodeCrypto:
		return []ir.APICall{
			{Method: fmt.Sprintf("nv set ipsec profile %s cipher %s mode %s",
				"default", n.ParamStr("cipher"), n.ParamStr("mode")), Idempotent: true},
		}

	case ir.NodeBGPPeer:
		iface := strings.TrimPrefix(n.ParamStr("peer_address"), "interface:")
		pg := n.ParamStr("peer_group")
		calls := []ir.APICall{
			{Method: fmt.Sprintf("nv set vrf default router bgp neighbor %s peer-group %s", iface, pg), Idempotent: true},
			{Method: fmt.Sprintf("nv set vrf default router bgp neighbor %s type unnumbered", iface), Idempotent: true},
			{Method: fmt.Sprintf("nv set vrf default router bgp peer-group %s remote-as external", pg), Idempotent: true},
		}
		if n.ParamBool("bfd_enabled") {
			calls = append(calls, ir.APICall{
				Method: fmt.Sprintf("nv set vrf default router bgp neighbor %s bfd enable on", iface), Idempotent: true,
			})
		}
		if n.ParamBool("afi_l2vpn_evpn") {
			calls = append(calls, ir.APICall{
				Method: "nv set vrf default router bgp address-family l2vpn-evpn enable on", Idempotent: true,
			})
		}
		if n.ParamBool("aspath_ignore") {
			calls = append(calls, ir.APICall{
				Method: "nv set vrf default router bgp path-selection multipath aspath-ignore on", Idempotent: true,
			})
		}
		return calls

	case ir.NodeEVPN:
		return []ir.APICall{
			{Method: "nv set evpn enable on", Idempotent: true},
			{Method: fmt.Sprintf("# EVPN VNI %d type %s", n.ParamInt("vni"), n.ParamStr("vni_type")), Idempotent: true},
		}

	case ir.NodePort:
		return []ir.APICall{
			{Method: fmt.Sprintf("# SR-IOV VF%d on SFC bridge (vlan %d, spoofcheck=%v)",
				n.ParamInt("vf_index"), n.ParamInt("vlan_id"), n.ParamBool("spoofcheck")), Idempotent: true},
		}

	default:
		return []ir.APICall{
			{Method: fmt.Sprintf("# [%s] %s — no NVIDIA mapping", n.Type, n.NodeID), Idempotent: true},
		}
	}
}

// ===========================================================================
// AMD Backend
// ===========================================================================

type AMDCodegen struct{}

func (b *AMDCodegen) Name() string { return "amd-pensando" }

func (b *AMDCodegen) Compile(g *ir.Graph) (*ir.Plan, error) {
	sorted, _ := TopologicalSort(g.Nodes)
	plan := &ir.Plan{
		PlanID: fmt.Sprintf("plan-amd-%s", g.GraphID), GraphID: g.GraphID,
		TargetNode: g.TargetNode, TargetVendor: ir.VendorAMD,
	}
	seq := uint32(0)
	for _, n := range sorted {
		var method string
		switch n.Type {
		case ir.NodeVRF:
			method = fmt.Sprintf("gRPC VrfService/VrfCreate(vrf=%s, vni=%d)", n.ParamStr("vrf_name"), n.ParamInt("l3_vni"))
		case ir.NodeTunnel:
			method = fmt.Sprintf("gRPC TunnelService/TunnelCreate(vxlan, vni=%d, vtep=%s)", n.ParamInt("vni"), n.ParamStr("local_vtep_ip"))
		case ir.NodeForwarding:
			method = fmt.Sprintf("gRPC RoutingService/RouteAdd(prefix=%s, vrf=%s)", n.ParamStr("prefix"), n.ParamStr("vrf_ref"))
		case ir.NodeBridging:
			method = fmt.Sprintf("gRPC L2Service/BridgeDomainCreate(vlan=%d)", n.ParamInt("vlan_id"))
		case ir.NodeACL:
			method = fmt.Sprintf("gRPC SecurityService/SecurityPolicyCreate(name=%s, action=%s)", n.ParamStr("acl_name"), n.ParamStr("action"))
		case ir.NodeConnTrack:
			method = fmt.Sprintf("gRPC FlowService/ConnTrackZoneCreate(zone=%s, max=%d)", n.ParamStr("zone_id"), n.ParamInt("max_entries"))
		case ir.NodeNAT:
			method = fmt.Sprintf("gRPC NatService/NatRuleAdd(type=%s)", n.ParamStr("nat_type"))
		case ir.NodeCrypto:
			method = fmt.Sprintf("gRPC CryptoService/IpsecSaCreate(cipher=%s)", n.ParamStr("cipher"))
		case ir.NodeBGPPeer:
			method = fmt.Sprintf("SONiC CONFIG_DB BGP_NEIGHBOR|%s (peer_group=%s)", n.ParamStr("peer_address"), n.ParamStr("peer_group"))
		case ir.NodeEVPN:
			method = fmt.Sprintf("SONiC CONFIG_DB VXLAN_TUNNEL_MAP|vtep|map_%d", n.ParamInt("vni"))
		case ir.NodePort:
			method = fmt.Sprintf("gRPC PortService/HostIfCreate(vf=%d)", n.ParamInt("vf_index"))
		default:
			method = fmt.Sprintf("# [%s] %s", n.Type, n.NodeID)
		}
		plan.APICalls = append(plan.APICalls, ir.APICall{Sequence: seq, IRNodeID: n.NodeID, Method: method, Idempotent: true})
		seq++
	}
	return plan, nil
}

// ===========================================================================
// Intel Backend
// ===========================================================================

type IntelCodegen struct{}

func (b *IntelCodegen) Name() string { return "intel-ipu" }

func (b *IntelCodegen) Compile(g *ir.Graph) (*ir.Plan, error) {
	sorted, _ := TopologicalSort(g.Nodes)
	plan := &ir.Plan{
		PlanID: fmt.Sprintf("plan-intel-%s", g.GraphID), GraphID: g.GraphID,
		TargetNode: g.TargetNode, TargetVendor: ir.VendorIntel,
	}
	seq := uint32(0)
	for _, n := range sorted {
		var method string
		switch n.Type {
		case ir.NodeVRF:
			method = fmt.Sprintf("P4Runtime WriteRequest table=vrf_classify action=set_vrf(vrf_id=%d)", n.ParamInt("table_id"))
		case ir.NodeTunnel:
			method = fmt.Sprintf("P4Runtime WriteRequest table=vxlan_encap action=do_vxlan_encap(vni=%d, vtep=%s)", n.ParamInt("vni"), n.ParamStr("local_vtep_ip"))
		case ir.NodeForwarding:
			method = fmt.Sprintf("P4Runtime WriteRequest table=ipv4_lpm match=%s action=set_nexthop", n.ParamStr("prefix"))
		case ir.NodeBridging:
			method = fmt.Sprintf("P4Runtime WriteRequest table=l2_fdb action=forward(vlan=%d)", n.ParamInt("vlan_id"))
		case ir.NodeACL:
			method = fmt.Sprintf("P4Runtime WriteRequest table=acl_%s priority=%d action=%s", n.ParamStr("direction"), n.ParamInt("priority"), n.ParamStr("action"))
		case ir.NodeConnTrack:
			method = fmt.Sprintf("P4Runtime WriteRequest table=ct_new action=ct_track(zone=%s)", n.ParamStr("zone_id"))
		case ir.NodeCrypto:
			method = fmt.Sprintf("P4Runtime WriteRequest table=ipsec_sa action=ipsec_encrypt(cipher=%s)", n.ParamStr("cipher"))
		case ir.NodeBGPPeer:
			iface := strings.TrimPrefix(n.ParamStr("peer_address"), "interface:")
			method = fmt.Sprintf("FRR-on-ACC: neighbor %s interface peer-group %s", iface, n.ParamStr("peer_group"))
			// Add the race window sync step
			plan.APICalls = append(plan.APICalls, ir.APICall{Sequence: seq, IRNodeID: n.NodeID, Method: method, Idempotent: true})
			seq++
			method = "P4Runtime WaitForSync (FRR→infrap4d route table sync — closes race window)"
		case ir.NodeEVPN:
			method = fmt.Sprintf("FRR-on-ACC: address-family l2vpn evpn, vni %d", n.ParamInt("vni"))
		case ir.NodePort:
			method = fmt.Sprintf("IPU-mgmt: idpf_vf_create(vf=%d, vlan=%d)", n.ParamInt("vf_index"), n.ParamInt("vlan_id"))
		default:
			method = fmt.Sprintf("# [%s] %s", n.Type, n.NodeID)
		}
		plan.APICalls = append(plan.APICalls, ir.APICall{Sequence: seq, IRNodeID: n.NodeID, Method: method, Idempotent: true})
		seq++
	}
	return plan, nil
}

// ===========================================================================
// Broadcom Backend (limited — many SW fallbacks)
// ===========================================================================

type BroadcomCodegen struct{}

func (b *BroadcomCodegen) Name() string { return "broadcom-stingray" }

func (b *BroadcomCodegen) Compile(g *ir.Graph) (*ir.Plan, error) {
	sorted, _ := TopologicalSort(g.Nodes)
	plan := &ir.Plan{
		PlanID: fmt.Sprintf("plan-brcm-%s", g.GraphID), GraphID: g.GraphID,
		TargetNode: g.TargetNode, TargetVendor: ir.VendorBroadcom,
	}
	seq := uint32(0)
	for _, n := range sorted {
		var method string
		fallback := false
		switch n.Type {
		case ir.NodeForwarding:
			method = fmt.Sprintf("TruFlow rule_create(prefix=%s)", n.ParamStr("prefix"))
		case ir.NodeACL:
			method = fmt.Sprintf("TruFlow acl_create(name=%s, action=%s)", n.ParamStr("acl_name"), n.ParamStr("action"))
		case ir.NodeCrypto:
			method = fmt.Sprintf("TruFlow crypto_create(cipher=%s)", n.ParamStr("cipher"))
		case ir.NodePort:
			method = fmt.Sprintf("SR-IOV VF create(index=%d)", n.ParamInt("vf_index"))
		default:
			method = fmt.Sprintf("SW-FALLBACK [%s] %s — not supported in TruFlow HW", n.Type, n.NodeID)
			fallback = true
		}
		plan.APICalls = append(plan.APICalls, ir.APICall{Sequence: seq, IRNodeID: n.NodeID, Method: method, Idempotent: true})
		if fallback {
			plan.FallbackNodes = append(plan.FallbackNodes, n.NodeID)
		}
		seq++
	}
	return plan, nil
}

// PrintPlan produces a human-readable view of a compiled plan.
func PrintPlan(p *ir.Plan) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("═══ Compiled Plan: %s ═══\n", p.PlanID))
	sb.WriteString(fmt.Sprintf("  Target:   %s [%s]\n", p.TargetNode, p.TargetVendor))
	sb.WriteString(fmt.Sprintf("  API Calls: %d\n", len(p.APICalls)))
	if len(p.FallbackNodes) > 0 {
		sb.WriteString(fmt.Sprintf("  Fallback:  %d nodes in SW path\n", len(p.FallbackNodes)))
	}
	sb.WriteString("\n")
	for _, c := range p.APICalls {
		prefix := "  "
		for _, fb := range p.FallbackNodes {
			if fb == c.IRNodeID {
				prefix = "⚠ "
				break
			}
		}
		sb.WriteString(fmt.Sprintf("  %s%3d. %-40s → %s\n", prefix, c.Sequence, c.IRNodeID, c.Method))
	}
	return sb.String()
}
