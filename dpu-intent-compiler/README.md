# DPU Intent Compiler

A vendor-agnostic intent compiler for SmartNIC/DPU offload orchestration, inspired by LLVM's frontend → IR → backend architecture.

## Architecture

```
   ┌─────────────────────────────────────────────────────┐
   │              Declarative Intents (CRDs)             │
   │   VPCIntent | SecurityPolicy | Storage | QoS | Tel  │
   └────────────────────────┬────────────────────────────┘
                            │ Parse + validate
                            ▼
   ┌─────────────────────────────────────────────────────┐
   │             Intent Frontend Compiler                │
   │  Schema validation → ref resolution → decomposition │
   │  → DAG construction → per-DPU scoping               │
   └────────────────────────┬────────────────────────────┘
                            │ Emit IR
                            ▼
   ┌─────────────────────────────────────────────────────┐
   │         DPU-IR (Intermediate Representation)        │
   │  Vendor-neutral DAG of networking primitives:       │
   │  ForwardingNode, TunnelNode, ACLNode, CryptoNode,   │
   │  VRFNode, CTNode, NATNode, StorageNode, PortNode,   │
   │  EVPNNode, BGPPeerNode, ECMPGroupNode, QoSNode,     │
   │  TelemetryNode, BridgingNode                        │
   └────────────────────────┬────────────────────────────┘
                            │ Optimize + capability check
                            ▼
   ┌─────────────────────────────────────────────────────┐
   │          Optimization & Validation Passes           │
   │  Rule merging → resource budgeting → capability     │
   │  gate → dead node elimination → dependency ordering │
   └─────┬──────────┬──────────┬──────────┬──────────────┘
         │          │          │          │
         ▼          ▼          ▼          ▼
   ┌──────────┐┌──────────┐┌──────────┐┌──────────┐
   │  NVIDIA  ││   AMD    ││  Intel   ││ Broadcom │
   │ Backend  ││ Backend  ││ Backend  ││ Backend  │
   │          ││          ││          ││          │
   │ NVUE/FRR ││SSDK gRPC ││P4Runtime ││ TruFlow │
   │ DPF CRDs ││SONiC SAI ││ infrap4d ││   API   │
   └──────────┘└──────────┘└──────────┘└──────────┘
         │          │          │          │
         ▼          ▼          ▼          ▼
   ┌──────────┐┌──────────┐┌──────────┐┌──────────┐
   │BlueField ││ Pensando ││Intel ICE ││ Stingray │
   │ eSwitch  ││   MPU    ││ Pipeline ││ TruFlow  │
   └──────────┘└──────────┘└──────────┘└──────────┘
```

## Directory Structure

```
dpu-intent-compiler/
├── proto/
│   ├── common/types.proto      # Shared types (IP, MAC, vendor enums)
│   ├── ir/ir.proto             # DPU-IR: 15 node types, resource costs, DAG
│   ├── intent/intents.proto    # 5 intent CRDs (VPC, Security, Storage, QoS, Telemetry)
│   └── capability/capability.proto  # DPU capability registry + VendorBackend gRPC service
├── backends/
│   ├── nvidia/backend.go       # IR → NVUE/FRR/DPF translation
│   ├── amd/backend.go          # IR → SSDK gRPC / SONiC SAI translation
│   ├── intel/backend.go        # IR → P4Runtime / infrap4d translation
│   └── broadcom/               # IR → TruFlow API (limited, many SW fallbacks)
├── compiler/
│   ├── frontend/               # Intent parsing, decomposition, DAG construction
│   ├── optimizer/              # Rule merging, resource budgeting, capability gate
│   └── reconciler/             # Three-way merge diff engine, drift detection
└── docs/
```

## IR Node Types

| Type | Purpose | NVIDIA | AMD | Intel | Broadcom |
|------|---------|--------|-----|-------|----------|
| ForwardingNode | L3 route/LPM | nl2docad→eSwitch | P4 table_add | P4Runtime ipv4_lpm | TruFlow rule |
| BridgingNode | L2 FDB/MAC | NVUE bridge | gRPC L2Service | P4Runtime l2_fdb | TruFlow rule |
| TunnelNode | VXLAN/Geneve | NVUE nve vxlan | gRPC TunnelService | P4Runtime vxlan_* | SW fallback |
| VRFNode | Tenant isolation | NVUE vrf | gRPC VrfService | P4Runtime vrf_classify | SW fallback |
| ACLNode | Stateless rules | NVUE acl | gRPC SecurityService | P4Runtime acl_* | TruFlow ACL |
| CTNode | Conn tracking | OVS-CT | 64M CT in P4 | P4Runtime ct_* | SW fallback |
| NATNode | SNAT/DNAT/PAT | OVS-CT NAT | gRPC NatService | P4Runtime nat_* | SW fallback |
| CryptoNode | IPsec/MACsec/PSP | NVUE ipsec | gRPC CryptoService | P4Runtime ipsec_sa + PSP | TruFlow crypto |
| StorageNode | NVMe-oF | SNAP service | gRPC StorageService | IPU NVMe accel | Native NVMe-oF |
| QoSNode | Rate/DSCP/sched | NVUE qos | gRPC QosService | P4Runtime qos_meter | SW fallback |
| TelemetryNode | IPFIX/mirror | DTS service | P4 inline IPFIX | P4Runtime mirror | SW fallback |
| PortNode | VF/SF binding | OVS bridge port | gRPC PortService | IDPF VF create | SR-IOV VF |
| EVPNNode | EVPN instance | NVUE evpn | SONiC VXLAN_TUNNEL_MAP | FRR on ACC | Not supported |
| BGPPeerNode | BGP session | NVUE BGP + FRR | SONiC BGP_NEIGHBOR | FRR on ACC | Not supported |
| ECMPGroupNode | ECMP nexthops | FRR multipath | gRPC EcmpGroupCreate | FRR multipath | Not supported |

## Key Design Decisions

1. **IR is the stability boundary**: Intent schemas evolve, vendor APIs change, but IR
   node types represent fundamental networking primitives that change very slowly.

2. **Resource costs are first-class**: Every IR node carries a ResourceCost struct
   estimating HW consumption. The optimizer validates against the DPU's ResourceBudget
   before codegen.

3. **Fallback is explicit**: Each IR node has a FallbackConfig specifying what happens
   if HW offload is unavailable (fail, software path, or skip).

4. **Backends are incremental**: The three-way diff engine (desired vs. current vs.
   last-applied) computes minimal changesets. Backends never reprogram the entire
   pipeline on every intent change.

5. **Reconciliation is continuous**: After applying, the reconciler reads back HW state
   and compares with desired state. Drift triggers re-application.
