package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/smartnic-orchestrator/dpu-intent-compiler/pkg/compiler"
	"github.com/smartnic-orchestrator/dpu-intent-compiler/pkg/intent"
	"github.com/smartnic-orchestrator/dpu-intent-compiler/pkg/ir"
)

func main() {
	fmt.Println("╔══════════════════════════════════════════════════════════════╗")
	fmt.Println("║        DPU Intent Compiler — Vendor-Agnostic Pipeline       ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════╝")
	fmt.Println()

	// -----------------------------------------------------------------------
	// Step 1: Load intent YAML files
	// -----------------------------------------------------------------------
	fmt.Println("▸ Loading VPC intent: examples/vpc-intent.yaml (embedded)")
	vpcIntent := loadEmbeddedVPCIntent()
	fmt.Printf("  ✓ VPC %q — %d subnets, VNI %d, %d nodes\n",
		vpcIntent.Spec.VPCName, len(vpcIntent.Spec.Subnets),
		vpcIntent.Spec.VNI, len(vpcIntent.Spec.Placement.Nodes))

	fmt.Println("▸ Loading security intent: (embedded)")
	secIntent := loadEmbeddedSecurityIntent()
	fmt.Printf("  ✓ Security %q — %d rules, IPsec=%v\n",
		secIntent.Metadata.Name, len(secIntent.Spec.Rules),
		secIntent.Spec.Encryption != nil && secIntent.Spec.Encryption.IPsecEnabled)
	fmt.Println()

	// -----------------------------------------------------------------------
	// Step 2: Set up capability registry (simulated)
	// -----------------------------------------------------------------------
	fmt.Println("▸ Initializing capability registry...")

	registry := map[string]compiler.NodeInfo{
		"worker-01": {
			Vendor: ir.VendorNVIDIA,
			Budget: ir.Budget{
				MaxFlowEntries: 3840000, MaxTCam: 256000, MaxCT: 1000000,
				MaxVNIs: 20, MaxVRFs: 20, MaxVFs: 16, MaxACLRules: 8192, MaxCryptoSAs: 1024,
			},
		},
		"worker-02": {
			Vendor: ir.VendorAMD,
			Budget: ir.Budget{
				MaxFlowEntries: 4000000, MaxTCam: 512000, MaxCT: 64000000,
				MaxVNIs: 64, MaxVRFs: 64, MaxVFs: 32, MaxACLRules: 16384, MaxCryptoSAs: 2048,
			},
		},
		"worker-03": {
			Vendor: ir.VendorIntel,
			Budget: ir.Budget{
				MaxFlowEntries: 2000000, MaxTCam: 128000, MaxCT: 2000000,
				MaxVNIs: 32, MaxVRFs: 32, MaxVFs: 16, MaxACLRules: 4096, MaxCryptoSAs: 512,
			},
		},
	}

	for name, info := range registry {
		fmt.Printf("  ✓ %s → %s (VNI:%d, CT:%dK, VF:%d)\n",
			name, info.Vendor, info.Budget.MaxVNIs,
			info.Budget.MaxCT/1000, info.Budget.MaxVFs)
	}
	fmt.Println()

	// -----------------------------------------------------------------------
	// Step 3: Frontend compilation — intent → IR graphs
	// -----------------------------------------------------------------------
	fmt.Println("▸ Frontend: compiling VPC intent to IR graphs...")
	frontend := &compiler.Frontend{Registry: registry}

	graphs, err := frontend.CompileVPC(vpcIntent)
	if err != nil {
		fatal("Frontend compilation failed: %v", err)
	}
	fmt.Printf("  ✓ Produced %d IR graphs (one per DPU)\n", len(graphs))

	fmt.Println("▸ Frontend: merging security policy into IR graphs...")
	if err := frontend.CompileSecurityPolicy(secIntent, graphs); err != nil {
		fatal("Security policy compilation failed: %v", err)
	}
	fmt.Printf("  ✓ Added ACL/CT/crypto nodes to all graphs\n")
	fmt.Println()

	// -----------------------------------------------------------------------
	// Step 4: Print IR graphs
	// -----------------------------------------------------------------------
	fmt.Println("▸ IR graphs:")
	fmt.Println(strings.Repeat("─", 64))
	for _, g := range graphs {
		fmt.Println(compiler.PrintGraph(g))
	}

	// -----------------------------------------------------------------------
	// Step 5: Optimization pass
	// -----------------------------------------------------------------------
	fmt.Println("▸ Running optimization passes...")
	opt := &compiler.Optimizer{}
	allPassed := true
	for _, g := range graphs {
		result := opt.Run(g)
		status := "PASS"
		if !result.Passed {
			status = "FAIL"
			allPassed = false
		}
		fmt.Printf("  [%s] %s (%s): ", status, g.TargetNode, g.TargetVendor)
		if len(result.Errors) > 0 {
			fmt.Printf("%d errors, %d warnings\n", len(result.Errors), len(result.Warnings))
			for _, e := range result.Errors {
				fmt.Printf("    ✗ %s\n", e)
			}
		} else if len(result.Warnings) > 0 {
			fmt.Printf("%d warnings\n", len(result.Warnings))
		} else {
			fmt.Println("clean")
		}
		for _, w := range result.Warnings {
			fmt.Printf("    ⚠ %s\n", w)
		}
	}
	fmt.Println()

	if !allPassed {
		fmt.Println("✗ Optimization failed — fix errors before proceeding to codegen")
		os.Exit(1)
	}

	// -----------------------------------------------------------------------
	// Step 6: Backend codegen — per-vendor API call plans
	// -----------------------------------------------------------------------
	fmt.Println("▸ Running vendor backend codegen...")
	fmt.Println(strings.Repeat("─", 64))

	for _, g := range graphs {
		backend := compiler.SelectBackend(g.TargetVendor)
		if backend == nil {
			fmt.Printf("  ✗ No backend for vendor %s\n", g.TargetVendor)
			continue
		}

		plan, err := backend.Compile(g)
		if err != nil {
			fmt.Printf("  ✗ Codegen failed for %s: %v\n", g.TargetNode, err)
			continue
		}

		fmt.Println(compiler.PrintPlan(plan))
	}

	// -----------------------------------------------------------------------
	// Summary
	// -----------------------------------------------------------------------
	fmt.Println(strings.Repeat("═", 64))
	fmt.Println("Compilation complete.")
	fmt.Printf("  Intent:     %s + %s\n", vpcIntent.Metadata.Name, secIntent.Metadata.Name)
	fmt.Printf("  IR graphs:  %d\n", len(graphs))
	fmt.Printf("  Vendors:    ")
	vendors := map[ir.Vendor]bool{}
	for _, g := range graphs {
		vendors[g.TargetVendor] = true
	}
	vlist := []string{}
	for v := range vendors {
		vlist = append(vlist, string(v))
	}
	fmt.Println(strings.Join(vlist, ", "))
	fmt.Println()
	fmt.Println("Next steps:")
	fmt.Println("  1. Review compiled plans above")
	fmt.Println("  2. Run with --apply to execute on DPUs")
	fmt.Println("  3. Reconciler will verify HW state matches IR")
}

// -----------------------------------------------------------------------
// Embedded intent data (mirrors examples/*.yaml)
// In production, use gopkg.in/yaml.v3 to parse YAML files.
// -----------------------------------------------------------------------

func loadEmbeddedVPCIntent() *intent.VPCIntent {
	return &intent.VPCIntent{
		APIVersion: "dpu.orchestrator.io/v1alpha1",
		Kind:       "VPCIntent",
		Metadata:   intent.Metadata{Name: "tenant-alpha-vpc", Namespace: "production"},
		Spec: intent.VPCSpec{
			TenantID: "tenant-alpha",
			VPCName:  "alpha-vpc",
			VNI:      10001,
			VRFName:  "vrf-alpha",
			Subnets: []intent.SubnetSpec{
				{Name: "web-tier", CIDR: "10.100.1.0/24", Gateway: "10.100.1.1", VlanID: 100, L2VNI: 100001, ARPSuppression: true},
				{Name: "app-tier", CIDR: "10.100.2.0/24", Gateway: "10.100.2.1", VlanID: 200, L2VNI: 100002, ARPSuppression: true},
				{Name: "db-tier", CIDR: "10.100.3.0/24", Gateway: "10.100.3.1", VlanID: 300, L2VNI: 100003, ARPSuppression: false},
			},
			EVPN: intent.EVPNSpec{
				RouteTargets:       []string{"65000:10001"},
				RouteDistinguisher: "auto",
				AdvertiseAllVNI:    true,
				AdvertiseDefaultGW: true,
			},
			BGPUnderlay: intent.BGPUnderlaySpec{
				PeerGroup: "fabric", Unnumbered: true, BFD: true,
				ECMP: true, ASpathIgnore: true, MaxPaths: 64,
			},
			Placement:   intent.PlacementSpec{Nodes: []string{"worker-01", "worker-02", "worker-03"}},
			OverlayMTU:  1400,
			UnderlayMTU: 9216,
			AnycastGateway: &intent.AnycastGWSpec{VirtualMAC: "44:39:39:ff:00:01"},
		},
	}
}

func loadEmbeddedSecurityIntent() *intent.SecurityPolicyIntent {
	return &intent.SecurityPolicyIntent{
		APIVersion: "dpu.orchestrator.io/v1alpha1",
		Kind:       "SecurityPolicyIntent",
		Metadata:   intent.Metadata{Name: "tenant-alpha-fw", Namespace: "production"},
		Spec: intent.SecurityPolicySpec{
			TargetVPC: "tenant-alpha-vpc",
			Rules: []intent.FirewallRule{
				{Name: "allow-ssh", Priority: 100, Direction: "ingress",
					Match: intent.FirewallMatch{Protocol: "tcp", SrcCIDR: "10.0.0.0/8", DstPort: 22}, Action: "allow", Stateful: true},
				{Name: "allow-https", Priority: 200, Direction: "ingress",
					Match: intent.FirewallMatch{Protocol: "tcp", DstPort: 443}, Action: "allow", Stateful: true},
				{Name: "allow-icmp", Priority: 300, Direction: "ingress",
					Match: intent.FirewallMatch{Protocol: "icmp"}, Action: "allow", Stateful: false},
				{Name: "deny-all", Priority: 9999, Direction: "ingress",
					Match: intent.FirewallMatch{Protocol: "any"}, Action: "deny", Stateful: false},
			},
			Encryption: &intent.EncryptionSpec{IPsecEnabled: true, IPsecMode: "transport", Cipher: "aes-gcm-256"},
			ConnTrack:  &intent.ConnTrackSpec{Enabled: true, TimeoutEstablishedSec: 300, TimeoutNewSec: 30, MaxConnections: 500000},
			DefaultAction: "deny",
		},
	}
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "FATAL: "+format+"\n", args...)
	os.Exit(1)
}
