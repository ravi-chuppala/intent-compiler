# DPU Vendor Offload Analysis & Migration Strategy

**Vendors**: Intel IPU | NVIDIA BlueField | AMD Pensando | Broadcom Thor
**Date**: April 2026
**Purpose**: Feature comparison, leaf-switch-to-DPU migration plan, common abstraction layer, phased implementation

---

## Slide 1: Vendor Hardware Overview

| Dimension | Intel IPU E2100/E2000 | NVIDIA BlueField-3 | AMD Pensando DSC-200 | Broadcom Thor (BCM5760X) |
|-----------|----------------------|--------------------|--------------------|------------------------|
| **ASIC** | Mount Evans | ConnectX-7 based | Naples | TruFlow |
| **CPU Cores** | ARM Neoverse N1 | 16x ARM Cortex-A78 | 2-4x ARM Cortex-A72 | ARM (integrated) |
| **Max Network Speed** | 200G | 400G | 200G | 400G |
| **PCIe** | Gen 4 x16 | Gen 5 x16 | Gen 4/5 | Gen 5 |
| **Architecture** | P4-programmable pipeline + NVMe-oF engine + QAT | Fixed-function eSwitch + powerful ARM compute | Fully P4-programmable ASIC pipeline | TruFlow engine + SONiC/DASH integration |
| **Key Strength** | Storage offload + P4 | Ecosystem breadth + GPU integration | Programmability + flow scale | Switch-to-DPU vertical integration |

---

## Slide 2: Common Offloadable Features (Supported by ALL 4 Vendors)

### Networking
| Feature | Description |
|---------|-------------|
| OVS / vSwitch datapath offload | Full virtual switch forwarding in hardware |
| Connection tracking (stateful) | Per-flow state tracking for stateful processing |
| ACLs (L2-L4) | Access control lists with thousands of rules |
| NAT (SNAT/DNAT) | Source and destination NAT for overlay traffic |
| Tunnel encap/decap | VXLAN, GRE, Geneve at line rate |
| QoS / traffic shaping | Hierarchical scheduling, per-flow rate limiting |
| RSS / flow steering | Programmable receive-side scaling |
| ECMP (hash-based) | Equal-cost multi-path forwarding |

### Storage
| Feature | Description |
|---------|-------------|
| NVMe-oF (NVMe over Fabrics) | Remote storage presented as local NVMe devices |
| virtio-blk emulation | Virtualized block storage for guest VMs |
| Inline compression | LZ4, deflate hardware acceleration |
| Inline storage encryption | AES-XTS for data-at-rest encryption |

### Security
| Feature | Description |
|---------|-------------|
| Inline IPsec | AES-GCM-128/256 at line rate (ESP) |
| TLS/SSL offload | kTLS record-layer symmetric crypto offload |
| Stateful firewall | Conntrack + ACL for iptables/nftables offload |
| Micro-segmentation | Per-VM/container security policy enforcement |
| Secure boot / HW root of trust | Independent trust chain on DPU silicon |

### Virtualization
| Feature | Description |
|---------|-------------|
| SR-IOV | Virtual Functions for VM passthrough |
| virtio-net acceleration | Hardware virtio network device emulation |
| Live migration support | Stateful flow table sync during VM migration |
| vDPA | vhost Data Path Acceleration |

### Telemetry & Infrastructure
| Feature | Description |
|---------|-------------|
| Per-flow counters | Hardware flow monitoring and statistics |
| Packet sampling (sFlow/IPFIX) | Hardware-assisted sampling and export |
| PTP/IEEE 1588 timestamping | Precision hardware timestamps |
| RoCEv2 (RDMA) | Full RDMA over Converged Ethernet |
| Checksum offload | L3/L4 checksum computation (IPv4, TCP, UDP) |
| TSO/LRO/GRO | Segmentation and receive offloads |

---

## Slide 3: Vendor-Specific Unique Features

| Unique Feature | Intel IPU | NVIDIA BlueField | AMD Pensando | Broadcom Thor |
|----------------|:---------:|:----------------:|:------------:|:-------------:|
| Fixed-function NVMe-oF target engine | **YES** | - | - | - |
| P4 programmable pipeline | **YES** (IPDK) | - | **YES** (native) | - |
| GPUDirect RDMA / Storage | - | **YES** | - | - |
| Hardware regex/DPI engine (RXP) | - | **YES** | - | - |
| Integrated QAT (compression + crypto) | **YES** | - | - | - |
| SNAP (HW virtio/NVMe emulation) | - | **YES** | - | - |
| ASAP2 (OVS TC-flower offload) | - | **YES** | - | - |
| Memory-mapped flow tables (millions) | - | - | **YES** | - |
| Leaf switch silicon integration (Tomahawk) | - | - | - | **YES** |
| DASH/SONiC native integration | Partial | Partial | - | **YES** |
| MACsec (802.1AE) | - | BF3 only | Naples only | **YES** (all gens) |
| 16 ARM cores (run services on DPU) | - | **YES** | - | - |
| InfiniBand support | - | **YES** | - | - |
| P4 portable across switch + DPU | **YES** (Tofino+IPU) | - | - | - |
| Scalable Functions (thousands of SFs) | - | **YES** | - | - |

### What This Means Per Vendor

**Intel IPU** -- Best for: storage-heavy workloads (dedicated NVMe-oF engine), custom protocol handling (P4), and environments needing both crypto and compression (QAT). Unique ability to share P4 programs between Tofino switches and IPUs.

**NVIDIA BlueField** -- Best for: broadest ecosystem needs, AI/ML GPU clusters (GPUDirect is unmatched), DPI/IDS/IPS workloads (RXP regex engine), and running actual services on the DPU (16 ARM cores). Most mature SDK (DOCA).

**AMD Pensando** -- Best for: maximum datapath programmability (entire pipeline is P4), cloud environments needing millions of concurrent flows (memory-mapped tables), and distributed middlebox replacement (L4 LB, service chaining on NIC).

**Broadcom Thor** -- Best for: SONiC-native data centers using Broadcom switching silicon. Unique vertical integration from NIC to ToR to spine (all Broadcom). DASH provides unified control plane across switch and DPU.

---

## Slide 4: SDK & Toolchain Comparison

| Dimension | Intel | NVIDIA | AMD Pensando | Broadcom |
|-----------|-------|--------|--------------|----------|
| **Primary SDK** | IPDK (open-source) | DOCA SDK | PenSDK (proprietary) | TruFlow SDK |
| **Programming Language** | P4-16, C | C, DPDK-based | P4-16 (proprietary compiler) | C, TruFlow API |
| **OPI Support** | Official bridge | Official bridge | Limited | Community bridge |
| **DPDK PMD** | Yes | Yes (mlx5) | Yes (ionic) | Yes (bnxt) |
| **SPDK Support** | Yes (native recipe) | Yes | Limited | Yes |
| **Openness** | Moderate | **High** (best documented) | **Low** (NDA required) | Semi-closed |
| **Management Interface** | Infrap4d (gRPC) | DOCA gRPC, BFB images | PSM (centralized) | SONiC/DASH |
| **Container Runtime on DPU** | Yes | Yes | Yes | Yes |
| **Kernel Driver** | Custom | mlx5_core (upstream) | ionic (upstream) | bnxt_en (upstream) |

---

## Slide 5: Leaf Switch vs DPU -- Function Classification

### Functions That MOVE to DPU (All Vendors Support)

| # | Function | Category | Rationale |
|---|----------|----------|-----------|
| 1 | OVS / vSwitch datapath | Networking | Per-server switching; frees host CPU cores |
| 2 | Connection tracking / stateful firewall | Security | Per-flow state is local to the server's VMs |
| 3 | NAT (tenant-side SNAT/DNAT) | Networking | East-west overlay traffic is per-server |
| 4 | VXLAN/Geneve/GRE tunnel encap/decap | Networking | Overlay termination at server endpoint; ToR sees only underlay |
| 5 | Micro-segmentation / per-VM ACLs | Security | Policy enforcement at VM boundary, before traffic enters network |
| 6 | IPsec / MACsec encryption | Security | End-to-end encryption at source server |
| 7 | NVMe-oF / storage virtualization | Storage | Storage disaggregation endpoint; remote storage as local |
| 8 | virtio emulation / SR-IOV management | Virtualization | Inherently per-server virtualization plane |
| 9 | Per-VM QoS / rate limiting | Networking | Tenant bandwidth enforcement at source |
| 10 | Per-flow telemetry / sampling | Telemetry | Flow-level visibility collected at server |
| 11 | Inline compression (storage/network) | Storage | Data reduction before traversing the network |

### Functions That STAY on Leaf Switch

| # | Function | Category | Rationale |
|---|----------|----------|-----------|
| 1 | Underlay routing (BGP/OSPF/IS-IS) | Routing | Fabric underlay is a network-level function |
| 2 | ECMP / fabric load balancing | Routing | Multi-path forwarding across fabric topology |
| 3 | Spanning Tree / L2 fabric control | L2 | Network-wide loop prevention |
| 4 | Inter-rack traffic engineering | Routing | Aggregate traffic management across many servers |
| 5 | ARP/ND suppression (at scale) | L2 | Broadcast suppression for entire rack |
| 6 | DHCP relay / infrastructure services | Services | Network-level service relay |
| 7 | Physical port management | Physical | Uplinks to spines, optics, breakouts |
| 8 | Infrastructure ACLs | Security | Management/control plane protection |
| 9 | Fabric-level sFlow/IPFIX | Telemetry | Rack/fabric aggregate sampling |

### Gray Area -- Architecture Dependent

| Function | Default Location | Notes |
|----------|-----------------|-------|
| L4 Load Balancing | Either | Hyperscalers run Maglev-style LB on DPUs; others use dedicated tiers |
| Provider-side NAT (public IP) | Gateway tier | Usually on dedicated NAT gateways, not per-server DPUs |
| RoCE/RDMA | DPU | But ToR must support ECN marking / PFC -- shared responsibility |
| INT (In-band Telemetry) | Both | DPU inserts INT headers; ToR adds hop-by-hop metadata |

---

## Slide 6: Common Abstraction Layer Architecture

```
+-----------------------------------------------------+
|            Intent / Orchestration Layer              |
|       (Intent Compiler / SDN Controller)             |
+-------------------------+---------------------------+
                          |
+-------------------------v---------------------------+
|           Vendor-Neutral API Layer                   |
|                                                      |
|   +----------+   +---------+   +----------------+   |
|   |   OPI    |   |  DASH   |   |  DPDK / SPDK   |   |
|   |  (gRPC)  |   | (SONiC) |   |  (datapath)    |   |
|   +----+-----+   +----+----+   +-------+--------+   |
|        |              |                |             |
+--------+--------------+----------------+-------------+
         |              |                |
+--------v--------------v----------------v-------------+
|              Vendor Bridge Layer                      |
|                                                      |
|  +---------+  +--------+  +----------+  +---------+  |
|  |  IPDK   |  |  DOCA  |  |  PenSDK  |  | TruFlow |  |
|  | (Intel) |  | (NVDA) |  |  (AMD)   |  |(Broadcom|  |
|  +----+----+  +---+----+  +----+-----+  +----+----+  |
|       |           |            |              |       |
+-------+-----------+------------+--------------+------+
        |           |            |              |
+-------v-----------v------------v--------------v------+
|                  DPU Hardware                         |
|  Mount Evans   BlueField    Naples/Elba    Thor      |
+------------------------------------------------------+
```

### Abstraction Layer Components

| Layer | Technology | Purpose |
|-------|-----------|---------|
| **Intent Layer** | Your Intent Compiler | Translate high-level policy intent to DPU configuration |
| **API - Networking** | OPI Networking API + DASH | Vendor-neutral flow, tunnel, ACL programming |
| **API - Storage** | OPI Storage API | Vendor-neutral NVMe-oF, virtio-blk configuration |
| **API - Security** | OPI Security API | Vendor-neutral IPsec, firewall, crypto configuration |
| **Datapath** | DPDK + SPDK | Common user-space packet and storage I/O |
| **Bridge** | Vendor-specific SDK | Translate OPI/DASH calls to hardware-specific APIs |

### OPI (Open Programmable Infrastructure) -- The Unifying Standard

- Linux Foundation project, active development
- gRPC/protobuf API definitions for storage, networking, security
- Official bridges: `opi-nvidia-bridge`, `opi-intel-bridge`, `opi-marvell-bridge`
- Community bridges: `opi-broadcom-bridge`
- Conformance test framework: `opi-test-framework`
- **Recommendation**: Use OPI as the primary abstraction; supplement with DASH for SONiC environments

---

## Slide 7: Phase 1 -- Foundation: Observability & Stateless Security

**Risk Level**: LOW
**Prerequisite**: DPU hardware installed, firmware loaded, basic connectivity

### Functions to Offload

| Function | Intel | NVIDIA | AMD | Broadcom |
|----------|:-----:|:------:|:---:|:--------:|
| Packet sampling / sFlow / IPFIX | Yes | Yes | Yes | Yes |
| Per-flow counters and monitoring | Yes | Yes | Yes | Yes |
| Inline IPsec (AES-GCM) | Yes | Yes | Yes | Yes |
| MACsec (802.1AE) | No | BF3 | Naples | Yes |
| L3/L4 checksum offload | Yes | Yes | Yes | Yes |
| TSO / LRO / GRO | Yes | Yes | Yes | Yes |
| RSS / flow steering | Yes | Yes | Yes | Yes |
| Basic stateless ACLs (L2-L4) | Yes | Yes | Yes | Yes |

### Abstraction
- **API**: OPI Security API + DPDK for basic offloads
- **Bridge**: Vendor-specific crypto and telemetry configuration

### Why Start Here
- Additive functions -- DPU failure means loss of offload, NOT loss of connectivity
- No changes to existing forwarding path
- Immediate CPU savings from crypto offload
- Builds operational confidence with DPU management

---

## Slide 8: Phase 2 -- Overlay Networking

**Risk Level**: MEDIUM
**Prerequisite**: Phase 1 stable in production

### Functions to Offload

| Function | Intel | NVIDIA | AMD | Broadcom |
|----------|:-----:|:------:|:---:|:--------:|
| OVS / vSwitch datapath offload | IPDK (P4) | ASAP2 | P4 pipeline | TruFlow/TC |
| VXLAN/Geneve/GRE tunnel encap/decap | Yes | Yes | Yes | Yes |
| Connection tracking (stateful) | P4 pipeline | eSwitch CT | P4 pipeline | TruFlow |
| NAT (SNAT/DNAT) | P4 | eSwitch | P4 | TruFlow |
| Per-VM QoS / rate limiting | Yes | Yes | Yes | Yes |
| Micro-segmentation / per-VM firewall | Yes | Yes | Yes | Yes |
| ECMP (per-host level) | Yes | Yes | Yes | Yes |

### Abstraction
- **API**: OPI Networking API + DASH (for SONiC environments)
- **Bridge**: OVS offload paths differ per vendor (TC-flower vs P4 vs ASAP2)

### Key Risk: DPU failure can isolate VMs from network
- **Mitigation**: Implement bump-in-the-wire bypass mode
- **Mitigation**: Maintain host-software OVS as fallback
- **Testing**: Validate live migration of VMs with offloaded flows

---

## Slide 9: Phase 3 -- Storage Offload & Advanced Services

**Risk Level**: MEDIUM-HIGH
**Prerequisite**: Phase 2 stable in production

### Functions to Offload

| Function | Intel | NVIDIA | AMD | Broadcom |
|----------|:-----:|:------:|:---:|:--------:|
| NVMe-oF (remote storage as local) | **HW engine** (best) | SNAP | SW on ARM | HW-assisted |
| virtio-blk / virtio-net HW emulation | HW | SNAP | HW | HW (Thor) |
| Inline storage compression | **QAT** (best) | BF3 engine | HW engine | HW engine |
| Storage encryption (AES-XTS) | Yes | Yes | Yes | Yes |
| SR-IOV / Scalable Functions | Yes | Yes (SFs unique) | Yes | Yes |
| Live migration with storage state | Yes | Yes | Yes | Yes |

### Abstraction
- **API**: OPI Storage API + SPDK
- **Bridge**: NVMe-oF implementation varies significantly per vendor

### Key Risk: Storage path failures are critical
- **Mitigation**: Multi-path I/O with host-side fallback
- **Mitigation**: Redundant DPU configurations for HA
- **Testing**: Stress test NVMe-oF under load with failure injection

---

## Slide 10: Phase 4 -- Full Disaggregation & Custom Services

**Risk Level**: HIGH COMPLEXITY
**Prerequisite**: Phase 3 production-proven

### Functions to Offload

| Function | Intel | NVIDIA | AMD | Broadcom |
|----------|:-----:|:------:|:---:|:--------:|
| L4 load balancing (Maglev-style) | P4 | DOCA | **P4** (best) | TruFlow |
| Service chaining on DPU | P4 | DOCA | **P4** (best) | Limited |
| Deep packet inspection / regex | No | **RXP** (best) | Limited | No |
| Custom protocol handling | **P4** (best) | No | **P4** (best) | No |
| INT (In-band Network Telemetry) | P4 | DOCA IFA | P4 | Limited |
| GPU-direct networking | No | **YES** (unique) | No | No |
| Full tenant isolation (trust domain) | Yes | Yes | Yes | Yes |

### Abstraction
- Custom intent compiler extensions per vendor-specific capability
- P4 programs for Intel/AMD; DOCA apps for NVIDIA; TruFlow rules for Broadcom

### Leaf Switch at This Phase
- **Reduced to**: Pure L3 underlay fabric element
- **Handles only**: BGP, ECMP, physical port management, fabric-level telemetry
- **DPU handles**: All per-tenant networking, security, storage, and custom services

---

## Slide 11: Vendor Selection Guide

| Use Case | Recommended Vendor | Key Differentiator |
|----------|-------------------|-------------------|
| Cloud / Hyperscaler (general purpose) | NVIDIA BlueField-3 | Broadest ecosystem, DOCA SDK, SNAP storage |
| Maximum datapath programmability | AMD Pensando DSC | Fully P4-programmable, millions of flows |
| Storage-intensive workloads | Intel IPU E2100 | Dedicated NVMe-oF engine, QAT compression |
| SONiC-native data center | Broadcom Thor | First-party Tomahawk + Thor + DASH integration |
| AI/ML GPU clusters | NVIDIA BlueField-3 | GPUDirect RDMA/Storage is unique and unmatched |
| Custom protocol / Telco | Intel IPU or AMD Pensando | P4 programmability for arbitrary pipeline |
| Multi-vendor / avoid lock-in | Use OPI abstraction | OPI bridges available for all major vendors |

---

## Slide 12: Implementation Recommendations

### Architecture Principles

1. **OPI as the abstraction layer** -- provides vendor-neutral gRPC APIs for networking, storage, and security
2. **DASH for SONiC environments** -- especially with Broadcom leaf switches
3. **Vendor bridge plugins** -- one per vendor (IPDK, DOCA, PenSDK, TruFlow)
4. **Common guest interfaces** -- virtio-net, virtio-blk, SR-IOV so host OS is vendor-agnostic

### Operational Principles

5. **Phase rollout by risk** -- telemetry/crypto -> overlay -> storage -> full disaggregation
6. **Maintain bypass mode** -- DPU failure must fall back to host-software processing
7. **Test live migration extensively** -- #1 operational risk with DPU-based networking
8. **Start with stateless offloads** before stateful (crypto/ACL before conntrack/NAT)

### Intent Compiler Integration

```
Intent Compiler Pipeline for DPU:

  User Intent (e.g., "isolate tenant A, encrypt east-west")
       |
       v
  Intent Parser -> Decompose into atomic operations
       |
       v
  Feature Mapper -> Map operations to DPU capabilities per vendor
       |
       v
  OPI API Generator -> Generate vendor-neutral gRPC calls
       |
       v
  Vendor Bridge -> Translate to IPDK / DOCA / PenSDK / TruFlow
       |
       v
  DPU Hardware -> Configure offload in silicon
```

---

## Slide 13: Summary -- Feature Heat Map

```
                         Intel   NVIDIA   AMD      Broadcom
                         IPU     BF3      Pensando Thor
                         ======  ======   ======   ========
NETWORKING
  OVS offload            +++     ++++     +++      +++
  Conntrack/NAT          +++     ++++     +++      +++
  Tunnel offload         +++     ++++     +++      +++
  QoS/shaping            +++     ++++     +++      +++

STORAGE
  NVMe-oF                +++++   ++++     ++       +++
  virtio emulation       ++++    ++++     +++      +++
  Compression            +++++   +++      +++      +++

SECURITY
  IPsec/crypto           ++++    ++++     ++++     ++++
  Firewall               +++     ++++     ++++     +++
  MACsec                 +        ++      ++       ++++
  DPI/Regex              +       +++++    ++       +

VIRTUALIZATION
  SR-IOV                 ++++    ++++     +++      +++
  Live migration         +++     ++++     +++      +++

PROGRAMMABILITY
  P4 support             +++++   +        +++++    +
  SDK openness           +++     +++++    +        ++
  OPI integration        ++++    +++++    ++       +++

ECOSYSTEM
  GPU integration        +       +++++    +        +
  Switch integration     +++     ++       +        +++++
  RDMA/RoCE maturity     +++     +++++    +++      +++

Legend: + = basic, +++++ = industry-leading
```

---

## Appendix A: Glossary

| Term | Definition |
|------|-----------|
| **DPU** | Data Processing Unit -- SmartNIC with programmable processing for infrastructure offload |
| **IPU** | Infrastructure Processing Unit -- Intel's term for DPU |
| **DSC** | Distributed Services Card -- AMD Pensando's term for DPU |
| **OPI** | Open Programmable Infrastructure -- Linux Foundation vendor-neutral DPU API |
| **DASH** | Disaggregated API for SONiC Hosts -- OCP standard for DPU networking via SONiC |
| **ASAP2** | Accelerated Switching and Packet Processing -- NVIDIA's OVS offload technology |
| **SNAP** | Software-defined Network Accelerated Processing -- NVIDIA's virtio/NVMe emulation |
| **IPDK** | Infrastructure Programmer Development Kit -- Intel's open-source DPU framework |
| **TruFlow** | Broadcom's programmable flow processing engine in Thor family |
| **QAT** | QuickAssist Technology -- Intel's crypto+compression accelerator |
| **RXP** | NVIDIA's hardware regex processing engine for DPI |
| **P4** | Programming Protocol-independent Packet Processors -- domain-specific language for packet processing |
| **OVS** | Open vSwitch -- software virtual switch |
| **NVMe-oF** | NVMe over Fabrics -- remote NVMe storage access protocol |
| **vDPA** | vhost Data Path Acceleration |
| **INT** | In-band Network Telemetry |

---

## Appendix B: Reference Links

| Resource | Description |
|----------|-------------|
| OPI Project | github.com/opiproject -- Vendor-neutral DPU APIs |
| DASH (SONiC) | github.com/sonic-net/DASH -- DPU networking for SONiC |
| IPDK | github.com/ipdk-io -- Intel IPU development kit |
| DOCA SDK | developer.nvidia.com/doca -- NVIDIA BlueField SDK |
| DPDK | dpdk.org -- Data Plane Development Kit |
| SPDK | spdk.io -- Storage Performance Development Kit |
