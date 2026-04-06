#!/usr/bin/env python3
"""
DPU Vendor Feature Analysis & Migration Strategy - PowerPoint Generator
Generates a comprehensive presentation covering Intel, NVIDIA, AMD Pensando, and Broadcom DPUs.
"""

from pptx import Presentation
from pptx.util import Inches, Pt, Emu
from pptx.dml.color import RGBColor
from pptx.enum.text import PP_ALIGN, MSO_ANCHOR
from pptx.enum.shapes import MSO_SHAPE
import os

# ── Color Palette ──
DARK_BG = RGBColor(0x1B, 0x1B, 0x2F)
ACCENT_BLUE = RGBColor(0x00, 0x7A, 0xCC)
ACCENT_GREEN = RGBColor(0x28, 0xA7, 0x45)
ACCENT_ORANGE = RGBColor(0xE8, 0x6C, 0x00)
ACCENT_RED = RGBColor(0xDC, 0x35, 0x45)
ACCENT_PURPLE = RGBColor(0x6F, 0x42, 0xC1)
LIGHT_GRAY = RGBColor(0xF0, 0xF0, 0xF0)
MED_GRAY = RGBColor(0xD0, 0xD0, 0xD0)
DARK_GRAY = RGBColor(0x33, 0x33, 0x33)
WHITE = RGBColor(0xFF, 0xFF, 0xFF)
BLACK = RGBColor(0x00, 0x00, 0x00)

# Vendor colors
INTEL_BLUE = RGBColor(0x00, 0x71, 0xC5)
NVIDIA_GREEN = RGBColor(0x76, 0xB9, 0x00)
AMD_RED = RGBColor(0xED, 0x1C, 0x24)
BCOM_RED = RGBColor(0xCC, 0x00, 0x00)

# Status colors for heatmap
HW_GREEN = RGBColor(0x28, 0xA7, 0x45)
SW_YELLOW = RGBColor(0xFF, 0xC1, 0x07)
NO_RED = RGBColor(0xDC, 0x35, 0x45)
PARTIAL_ORANGE = RGBColor(0xFD, 0x7E, 0x14)

prs = Presentation()
prs.slide_width = Inches(13.333)
prs.slide_height = Inches(7.5)
SLIDE_W = Inches(13.333)
SLIDE_H = Inches(7.5)


def add_bg(slide, color=DARK_BG):
    bg = slide.background
    fill = bg.fill
    fill.solid()
    fill.fore_color.rgb = color


def add_shape(slide, left, top, width, height, fill_color, text="", font_size=12,
              font_color=WHITE, bold=False, alignment=PP_ALIGN.CENTER):
    shape = slide.shapes.add_shape(MSO_SHAPE.ROUNDED_RECTANGLE, left, top, width, height)
    shape.fill.solid()
    shape.fill.fore_color.rgb = fill_color
    shape.line.fill.background()
    if text:
        tf = shape.text_frame
        tf.word_wrap = True
        p = tf.paragraphs[0]
        p.text = text
        p.font.size = Pt(font_size)
        p.font.color.rgb = font_color
        p.font.bold = bold
        p.alignment = alignment
    return shape


def add_rect(slide, left, top, width, height, fill_color):
    shape = slide.shapes.add_shape(MSO_SHAPE.RECTANGLE, left, top, width, height)
    shape.fill.solid()
    shape.fill.fore_color.rgb = fill_color
    shape.line.fill.background()
    return shape


def add_text_box(slide, left, top, width, height, text, font_size=14,
                 font_color=WHITE, bold=False, alignment=PP_ALIGN.LEFT):
    txBox = slide.shapes.add_textbox(left, top, width, height)
    tf = txBox.text_frame
    tf.word_wrap = True
    p = tf.paragraphs[0]
    p.text = text
    p.font.size = Pt(font_size)
    p.font.color.rgb = font_color
    p.font.bold = bold
    p.alignment = alignment
    return txBox


def add_bullet_list(slide, left, top, width, height, items, font_size=13,
                    font_color=WHITE, bold_first=False):
    txBox = slide.shapes.add_textbox(left, top, width, height)
    tf = txBox.text_frame
    tf.word_wrap = True
    for i, item in enumerate(items):
        if i == 0:
            p = tf.paragraphs[0]
        else:
            p = tf.add_paragraph()
        p.text = f"  {item}"
        p.font.size = Pt(font_size)
        p.font.color.rgb = font_color
        p.space_after = Pt(4)
        if bold_first and i == 0:
            p.font.bold = True
    return txBox


def add_table(slide, left, top, width, height, rows, cols, data, col_widths=None,
              header_color=ACCENT_BLUE, row_colors=None):
    table_shape = slide.shapes.add_table(rows, cols, left, top, width, height)
    table = table_shape.table

    if col_widths:
        for i, w in enumerate(col_widths):
            table.columns[i].width = w

    for r in range(rows):
        for c in range(cols):
            cell = table.cell(r, c)
            cell.text = data[r][c] if r < len(data) and c < len(data[r]) else ""
            for paragraph in cell.text_frame.paragraphs:
                paragraph.font.size = Pt(10)
                paragraph.font.color.rgb = WHITE if r == 0 else BLACK
                paragraph.font.bold = (r == 0)
                paragraph.alignment = PP_ALIGN.LEFT

            if r == 0:
                cell.fill.solid()
                cell.fill.fore_color.rgb = header_color
            elif row_colors and r < len(row_colors):
                cell.fill.solid()
                cell.fill.fore_color.rgb = row_colors[r]
            else:
                cell.fill.solid()
                cell.fill.fore_color.rgb = WHITE if r % 2 == 1 else LIGHT_GRAY

    return table_shape


def slide_title(slide, title, subtitle=""):
    add_rect(slide, Inches(0), Inches(0), SLIDE_W, Inches(1.0), ACCENT_BLUE)
    add_text_box(slide, Inches(0.5), Inches(0.15), Inches(12), Inches(0.5),
                 title, font_size=28, font_color=WHITE, bold=True)
    if subtitle:
        add_text_box(slide, Inches(0.5), Inches(0.6), Inches(12), Inches(0.35),
                     subtitle, font_size=14, font_color=RGBColor(0xCC, 0xDD, 0xFF))


# ═══════════════════════════════════════════════════════════════
# SLIDE 1: Title
# ═══════════════════════════════════════════════════════════════
slide = prs.slides.add_slide(prs.slide_layouts[6])  # blank
add_bg(slide, RGBColor(0x0A, 0x0A, 0x1A))

add_rect(slide, Inches(0), Inches(0), SLIDE_W, Inches(0.08), ACCENT_BLUE)
add_rect(slide, Inches(0), Inches(7.42), SLIDE_W, Inches(0.08), ACCENT_BLUE)

add_text_box(slide, Inches(1), Inches(1.5), Inches(11), Inches(1.2),
             "DPU Vendor Feature Analysis", font_size=44, font_color=WHITE, bold=True,
             alignment=PP_ALIGN.CENTER)
add_text_box(slide, Inches(1), Inches(2.7), Inches(11), Inches(0.8),
             "& Leaf Switch Migration Strategy", font_size=36, font_color=ACCENT_BLUE, bold=True,
             alignment=PP_ALIGN.CENTER)

# Vendor boxes
vendors = [
    ("Intel IPU", INTEL_BLUE, Inches(1.5)),
    ("NVIDIA BlueField", NVIDIA_GREEN, Inches(4.2)),
    ("AMD Pensando", AMD_RED, Inches(6.9)),
    ("Broadcom", BCOM_RED, Inches(9.6)),
]
for name, color, left in vendors:
    add_shape(slide, left, Inches(4.2), Inches(2.2), Inches(0.7), color, name,
              font_size=16, font_color=WHITE, bold=True)

add_text_box(slide, Inches(1), Inches(5.5), Inches(11), Inches(0.5),
             "Common Features | Vendor-Specific Capabilities | Migration Classification | Phased Implementation",
             font_size=16, font_color=MED_GRAY, alignment=PP_ALIGN.CENTER)

add_text_box(slide, Inches(1), Inches(6.3), Inches(11), Inches(0.4),
             "Infrastructure Offload & Abstraction Layer Design",
             font_size=14, font_color=RGBColor(0x88, 0x88, 0xAA), alignment=PP_ALIGN.CENTER)


# ═══════════════════════════════════════════════════════════════
# SLIDE 2: Vendor Platform Summary
# ═══════════════════════════════════════════════════════════════
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide, WHITE)
slide_title(slide, "Vendor Platform Hardware Comparison")

data = [
    ["Specification", "Intel E2100/E2200", "NVIDIA BF-2 / BF-3", "AMD Pensando DSC-200", "Broadcom Stingray/Thor2"],
    ["CPU Cores", "16x N1 / 24x N2", "8x A72 / 16x A78", "16x A72 @ 3GHz", "8x A72 / None (Thor2)"],
    ["Accelerator", "P4 FXP Pipeline", "ConnectX-6/7 + DPA(BF3)", "144 MPUs @ 2GHz", "TruFlow CFA"],
    ["Network Speed", "200G / 400G", "200G / 400G", "200G / 400G(Salina)", "100G / 400G(Thor2)"],
    ["PCIe", "Gen 4 / Gen 5", "Gen 4 / Gen 5", "Gen 4 x32", "Gen 3 / Gen 5"],
    ["Memory", "LPDDR4x / LPDDR5", "16GB DDR4 / 32GB DDR5", "DDR4 8-64GB", "DDR4 / N/A (Thor2)"],
    ["CT Entries", "16M / 64M", "1M (software)", "64M (hardware)", "HW CT (TruFlow)"],
    ["IPsec Conn.", "16M / 64M", "100G / 400G line-rate", "Line-rate", "100G / 400G"],
    ["SDK/Toolkit", "IPDK / P4 / TDI", "DOCA SDK (20+ libs)", "SSDK / P4 / PSM", "DPDK bnxt / TruFlow"],
    ["Multi-Host", "Up to 4 hosts (E2200)", "No", "Yes", "2-4 hosts (Thor2)"],
]

add_table(slide, Inches(0.3), Inches(1.2), Inches(12.7), Inches(5.8),
          len(data), 5, data,
          col_widths=[Inches(1.8), Inches(2.7), Inches(2.7), Inches(2.7), Inches(2.8)])


# ═══════════════════════════════════════════════════════════════
# SLIDE 3: Architecture Comparison
# ═══════════════════════════════════════════════════════════════
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide, WHITE)
slide_title(slide, "Programming Model & Architecture Comparison")

archs = [
    ("Intel IPU", INTEL_BLUE, Inches(0.4),
     ["P4-programmable FXP pipeline", "PNA + PSA P4 architectures",
      "Table Driven Interface (TDI)", "DPDK + P4 DPDK dataplane",
      "SPDK for storage I/O", "P4Runtime + OpenConfig + gNMI",
      "eBPF via P4 eBPF target", "QAT-derived crypto/compression"]),
    ("NVIDIA BlueField", NVIDIA_GREEN, Inches(3.5),
     ["DOCA SDK (\"CUDA for DPUs\")", "ASAP2 eSwitch offload engine",
      "DOCA Flow pipe programming", "DPA cores (BF-3) - C programmable",
      "TC Flower / OVS-DPDK offload", "Representor-based port model",
      "Async task/event Progress Engine", "Zero-copy memory architecture"]),
    ("AMD Pensando", AMD_RED, Inches(6.6),
     ["P4 compiler + SSDK", "144 MPUs software-in-silicon",
      "4 pipelines: Ingress/Egress/Rx/Tx", "Auto-gen C APIs + gRPC protobuf",
      "PSM centralized management", "ionic driver family (6 drivers)",
      "Timer events + async processing", "Shared memory MPU-ARM"]),
    ("Broadcom", BCOM_RED, Inches(9.7),
     ["TruFlow CFA hardware block", "Driver-managed flow tables",
      "TC Flower / OpenFlow / rte_flow", "ARM Linux (Stingray only)",
      "DPDK bnxt PMD", "Multi-stage flow processing",
      "Hardware context management", "No firmware dependency (Thor)"]),
]

for name, color, left, items in archs:
    add_shape(slide, left, Inches(1.2), Inches(2.9), Inches(0.55), color, name,
              font_size=16, font_color=WHITE, bold=True)
    add_bullet_list(slide, left + Inches(0.1), Inches(1.85), Inches(2.8), Inches(4.5),
                    items, font_size=10, font_color=DARK_GRAY)


# ═══════════════════════════════════════════════════════════════
# SLIDE 4: Common Networking Features
# ═══════════════════════════════════════════════════════════════
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide, WHITE)
slide_title(slide, "Common Offloadable Features: Networking",
            "Features supported by ALL four DPU vendors in hardware")

features = [
    ["Feature", "Description", "Intel IPU", "NVIDIA BF", "AMD Pensando", "Broadcom"],
    ["OVS Offload", "Full OVS dataplane offload to HW", "P4-OVS", "ASAP2 eSwitch", "P4 pipeline", "TruFlow/TC"],
    ["Connection Tracking", "Stateful flow tracking in HW", "P4 CT tables", "HW CT offload", "64M entries HW", "TruFlow CT"],
    ["ACLs", "L2/L3/L4 packet filtering", "LPM/WCM/LEM", "DOCA ACL pipe", "Millions entries", "CFA ACL"],
    ["NAT (SNAT/DNAT)", "Address translation offload", "P4 pipeline", "CT+NAT action", "P4 at line rate", "rte_flow mod"],
    ["VXLAN Encap/Decap", "Overlay tunnel termination", "HW encap/decap", "tunnel_key set", "P4 pipeline", "Stateless offload"],
    ["Geneve Tunneling", "Generic overlay protocol", "Added late 2024", "HW offload", "Via P4", "HW offload"],
    ["QoS / Policing", "Rate limiting & traffic shaping", "Per-flow QoS", "RFC 2697/2698", "Rx/Tx policers", "rte_flow meter"],
    ["Load Balancing", "L4 traffic distribution", "K8s LB/ECMP", "Hash pipe/RSS", "Server LB in P4", "RSS/flow rules"],
    ["SR-IOV", "HW I/O virtualization", "1K VFs (E2200)", "126 VFs/port", "VF isolation", "VF management"],
    ["RDMA / RoCE", "Remote DMA networking", "RoCEv2 + HW CC", "RoCEv2 + GDR", "ionic_rdma", "RoCE v2 HW CC"],
    ["L2/L3 Forwarding", "MAC learning + IP routing", "P4 FXP", "eSwitch + ARM", "1M routes LPM", "Flow rules"],
    ["ECMP", "Multi-path load sharing", "Supported", "Distributed", "Supported", "Supported"],
    ["LAG/LACP", "Link aggregation", "802.3ad", "Supported", "Supported", "Supported"],
]

add_table(slide, Inches(0.2), Inches(1.15), Inches(12.9), Inches(6.0),
          len(features), 6, features,
          col_widths=[Inches(1.6), Inches(2.5), Inches(2.2), Inches(2.2), Inches(2.2), Inches(2.2)])


# ═══════════════════════════════════════════════════════════════
# SLIDE 5: Common Security Features
# ═══════════════════════════════════════════════════════════════
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide, WHITE)
slide_title(slide, "Common Offloadable Features: Security",
            "Security features supported across all DPU vendors")

data = [
    ["Feature", "Description", "Intel IPU", "NVIDIA BF", "AMD Pensando", "Broadcom"],
    ["IPsec Inline", "HW crypto + encap/decap", "16M-64M conns", "Full pkt offload", "Line-rate inline", "400G (Thor2)"],
    ["TLS Offload", "TLS/SSL acceleration", "DTLS/QUIC crypto", "400G line-rate", "TLS/DTLS + proxy", "TLS/SSH HW"],
    ["Crypto Accel.", "AES-GCM/AES-XTS HW", "QAT LCE engine", "DOCA AES-GCM", "AES-XTS at rate", "BroadSafe"],
    ["Secure Boot", "HW root of trust", "Supported", "HW RoT + attest", "Supported", "Silicon RoT"],
    ["Stateful FW", "Connection-aware firewall", "FW inline accel", "Distributed FW", "Enterprise+ALG", "Via OVS CT"],
    ["Micro-segmentation", "Per-workload isolation", "CT + ACLs", "Flow-based", "PSM managed", "OVS offload"],
]

add_table(slide, Inches(0.3), Inches(1.2), Inches(12.7), Inches(3.8),
          len(data), 6, data,
          col_widths=[Inches(1.7), Inches(2.3), Inches(2.2), Inches(2.2), Inches(2.2), Inches(2.1)])

# Additional security notes
add_text_box(slide, Inches(0.5), Inches(5.2), Inches(12), Inches(0.4),
             "Vendor-Specific Security Differentiators:", font_size=14,
             font_color=DARK_GRAY, bold=True)

notes = [
    ("Intel:", "PSP protocol (E2200), asymmetric crypto RSA/ECDHE (E2200 LCE)", INTEL_BLUE),
    ("NVIDIA:", "MACsec 802.1AE at line rate, RegEx/DPI engine 50Gb/s, Suricata/Snort accel", NVIDIA_GREEN),
    ("Pensando:", "DDoS protection (SYN/flood/frag/PoD), ALG support, PSM HA policy mgmt", AMD_RED),
    ("Broadcom:", "BroadSafe technology, HW attestation, silicon RoT (Thor2)", BCOM_RED),
]
y = Inches(5.7)
for label, desc, color in notes:
    add_shape(slide, Inches(0.5), y, Inches(1.2), Inches(0.3), color, label,
              font_size=10, font_color=WHITE, bold=True)
    add_text_box(slide, Inches(1.8), y, Inches(10), Inches(0.3), desc,
                 font_size=10, font_color=DARK_GRAY)
    y += Inches(0.35)


# ═══════════════════════════════════════════════════════════════
# SLIDE 6: Common Storage Features
# ═══════════════════════════════════════════════════════════════
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide, WHITE)
slide_title(slide, "Common Offloadable Features: Storage",
            "Storage acceleration and virtualization across vendors")

data = [
    ["Feature", "Description", "Intel IPU", "NVIDIA BF", "AMD Pensando", "Broadcom"],
    ["NVMe-oF", "NVMe over Fabrics", "TCP + RDMA", "SNAP + TCP accel", "RDMA + TCP", "First 100G (Stingray)"],
    ["NVMe Emulation", "Virtual NVMe to host", "Optane-derived", "NVMe SNAP", "PCIe emulation", "PF + 64 VFs"],
    ["AES-XTS Encrypt", "Data-at-rest encryption", "Inline crypto", "200G/400G", "At wire rate", "Stingray engine"],
    ["Compression", "HW compress/decompress", "ZStandard (QAT)", "Deflate/LZ4", "HW engines", "Stingray HW"],
    ["virtio-blk", "Virtual block storage", "Supported + hotplug", "Virtio-blk SNAP", "Supported", "N/A (Thor2)"],
    ["Erasure Coding", "RAID-like redundancy", "SW on ARM", "HW (BF-3 only)", "Supported", "HW (Stingray)"],
]

add_table(slide, Inches(0.3), Inches(1.2), Inches(12.7), Inches(3.8),
          len(data), 6, data,
          col_widths=[Inches(1.7), Inches(2.3), Inches(2.2), Inches(2.2), Inches(2.2), Inches(2.1)])

# Storage differentiators
add_text_box(slide, Inches(0.5), Inches(5.3), Inches(12), Inches(0.4),
             "Vendor-Specific Storage Differentiators:", font_size=14,
             font_color=DARK_GRAY, bold=True)
notes = [
    ("Intel:", "Ceph RBD backend, SPDK bdev abstraction, virtio-scsi, PCIe hotplug", INTEL_BLUE),
    ("NVIDIA:", "GPUDirect Storage (60+ GB/s), 18M IOPS (BF-3), T10 DIF integrity", NVIDIA_GREEN),
    ("Pensando:", "SHA-3 deduplication, CRC-64/CRC-32 checksum accel, PCIe root complex mode", AMD_RED),
    ("Broadcom:", "RAID HW accelerator, dedup engine, 20M+ IOPS NVMe-oF (Stingray)", BCOM_RED),
]
y = Inches(5.8)
for label, desc, color in notes:
    add_shape(slide, Inches(0.5), y, Inches(1.2), Inches(0.3), color, label,
              font_size=10, font_color=WHITE, bold=True)
    add_text_box(slide, Inches(1.8), y, Inches(10), Inches(0.3), desc,
                 font_size=10, font_color=DARK_GRAY)
    y += Inches(0.35)


# ═══════════════════════════════════════════════════════════════
# SLIDE 7: Common Virtualization Features
# ═══════════════════════════════════════════════════════════════
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide, WHITE)
slide_title(slide, "Common Offloadable Features: Virtualization",
            "Compute and virtualization offload capabilities")

data = [
    ["Feature", "Description", "Intel IPU", "NVIDIA BF", "AMD Pensando", "Broadcom"],
    ["SR-IOV", "PCIe I/O virtualization", "1K VFs (E2200)", "126 VFs/port", "VF isolation", "SR-IOV + VMQ"],
    ["vDPA", "virtio data path accel", "HW vDPA", "320% throughput", "pds_vdpa driver", "N/A (Thor2)"],
    ["Live Migration", "VM migration support", "vDPA + SW relay", "vhost HA stack", "VFIO support", "Stingray only"],
    ["vHost", "vhost-user backend", "DPDK vhost", "DPDK vhost accel", "Supported", "Stingray only"],
    ["virtio-net", "Virtual NIC to guest", "HW hypervisor", "HW emulation", "ionic driver", "Stingray"],
    ["Multi-Tenant", "Tenant isolation", "HW isolation", "SF/VF/eSwitch", "Per-workload", "VF + VLAN"],
]

add_table(slide, Inches(0.3), Inches(1.2), Inches(12.7), Inches(3.8),
          len(data), 6, data,
          col_widths=[Inches(1.7), Inches(2.3), Inches(2.2), Inches(2.2), Inches(2.2), Inches(2.1)])

# Key differentiators
add_text_box(slide, Inches(0.5), Inches(5.3), Inches(12), Inches(0.4),
             "Vendor-Specific Virtualization Differentiators:", font_size=14,
             font_color=DARK_GRAY, bold=True)
notes = [
    ("Intel:", "Hardware hypervisor (direct device presentation), multi-host up to 4 servers, CDQs for K8s pods", INTEL_BLUE),
    ("NVIDIA:", "Scalable Functions (no PCIe SR-IOV needed), DPU/NIC/SmartNIC operating modes, DASH/SmartSwitch", NVIDIA_GREEN),
    ("Pensando:", "CMB-rings (descriptor rings in controller memory), VFIO passthrough, multi-host connectivity", AMD_RED),
    ("Broadcom:", "VMware NetQueue, Xen/KVM multiqueue, Thor2 multi-host bandwidth split", BCOM_RED),
]
y = Inches(5.8)
for label, desc, color in notes:
    add_shape(slide, Inches(0.5), y, Inches(1.2), Inches(0.3), color, label,
              font_size=10, font_color=WHITE, bold=True)
    add_text_box(slide, Inches(1.8), y, Inches(10), Inches(0.3), desc,
                 font_size=10, font_color=DARK_GRAY)
    y += Inches(0.35)


# ═══════════════════════════════════════════════════════════════
# SLIDE 8: Feature Heatmap Matrix
# ═══════════════════════════════════════════════════════════════
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide, WHITE)
slide_title(slide, "Comprehensive Feature Support Heatmap",
            "HW = Hardware Offload | SW = Software on ARM | -- = Not Available")

features_heatmap = [
    # (Feature, Intel, NVIDIA, Pensando, Broadcom)
    ("OVS Offload", "HW", "HW", "HW", "HW"),
    ("Connection Tracking", "HW", "HW", "HW", "HW"),
    ("ACLs", "HW", "HW", "HW", "HW"),
    ("NAT", "HW", "HW", "HW", "HW"),
    ("VXLAN", "HW", "HW", "HW", "HW"),
    ("Geneve", "HW", "HW", "HW", "HW"),
    ("GRE", "P4", "HW", "P4", "HW"),
    ("MACsec", "--", "HW(BF3)", "--", "--"),
    ("IPsec Inline", "HW", "HW", "HW", "HW"),
    ("TLS Offload", "HW", "HW", "HW", "HW"),
    ("DPI/RegEx", "--", "HW", "--", "--"),
    ("DDoS Protection", "--", "--", "HW", "--"),
    ("NVMe-oF", "HW", "HW", "HW", "HW*"),
    ("Compression", "HW", "HW", "HW", "HW*"),
    ("Erasure Coding", "SW", "HW(BF3)", "HW", "HW*"),
    ("RAID", "SW", "SW", "HW", "HW*"),
    ("GPUDirect Storage", "--", "HW", "--", "--"),
    ("SR-IOV", "HW", "HW", "HW", "HW"),
    ("vDPA", "HW", "HW", "HW", "--"),
    ("Scalable Functions", "--", "HW", "--", "--"),
    ("Live Migration", "HW", "HW", "SW", "SW*"),
    ("P4 Programmable", "HW", "--", "HW", "--"),
    ("DPA/Custom Cores", "--", "HW(BF3)", "144 MPU", "--"),
]

# Build heatmap as colored cells
y_start = Inches(1.2)
row_h = Inches(0.24)
col_x = [Inches(0.3), Inches(3.5), Inches(5.6), Inches(7.7), Inches(9.8)]
col_w = [Inches(3.0), Inches(2.0), Inches(2.0), Inches(2.0), Inches(2.0)]

# Headers
headers = ["Feature", "Intel IPU", "NVIDIA BF", "AMD Pensando", "Broadcom"]
for i, (x, w, h) in enumerate(zip(col_x, col_w, headers)):
    add_shape(slide, x, y_start, w, Inches(0.3), ACCENT_BLUE, h,
              font_size=11, font_color=WHITE, bold=True)

def status_color(val):
    if val.startswith("HW"):
        return HW_GREEN
    elif val in ("P4", "SW"):
        return SW_YELLOW
    elif val == "--":
        return RGBColor(0xEE, 0xEE, 0xEE)
    else:
        return PARTIAL_ORANGE

for idx, (feat, intel, nvidia, pensando, bcom) in enumerate(features_heatmap):
    y = y_start + Inches(0.32) + idx * row_h
    bg = LIGHT_GRAY if idx % 2 == 0 else WHITE
    add_shape(slide, col_x[0], y, col_w[0], row_h, bg, feat,
              font_size=9, font_color=DARK_GRAY, bold=False, alignment=PP_ALIGN.LEFT)
    for ci, val in enumerate([intel, nvidia, pensando, bcom]):
        add_shape(slide, col_x[ci + 1], y, col_w[ci + 1], row_h,
                  status_color(val), val,
                  font_size=9, font_color=WHITE if val != "--" else DARK_GRAY, bold=False)

# Legend
add_text_box(slide, Inches(0.3), Inches(7.0), Inches(12), Inches(0.3),
             "* Stingray only (BCM58800 SoC)    |    HW = Line-rate hardware    |    P4/SW = Programmable/Software    |    -- = Not supported",
             font_size=9, font_color=DARK_GRAY)


# ═══════════════════════════════════════════════════════════════
# SLIDE 9: Intel-Specific Features
# ═══════════════════════════════════════════════════════════════
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide, WHITE)
add_rect(slide, Inches(0), Inches(0), SLIDE_W, Inches(1.0), INTEL_BLUE)
add_text_box(slide, Inches(0.5), Inches(0.15), Inches(12), Inches(0.5),
             "Intel IPU - Vendor-Specific Features", font_size=28, font_color=WHITE, bold=True)
add_text_box(slide, Inches(0.5), Inches(0.6), Inches(12), Inches(0.35),
             "E2000 / E2100 / E2200 (Mount Evans / Mount Morgan)",
             font_size=14, font_color=RGBColor(0xCC, 0xDD, 0xFF))

boxes = [
    ("P4 FXP Pipeline", Inches(0.3), Inches(1.3), Inches(3.9),
     ["P4-programmable Flexible Packet Processor",
      "PNA + PSA P4 architectures",
      "Multi-pass per packet (decap then FW)",
      "LEM/SEM/WCM/LPM table types",
      "Runtime pipeline reload via P4Runtime"]),
    ("IPDK Recipes", Inches(0.3), Inches(3.5), Inches(3.9),
     ["Infra Networking: OVS+VXLAN+IPsec+QoS",
      "Virtual Block Storage: NVMe-oF+Ceph",
      "Firewall Inline Acceleration",
      "K8s PaaS Offload: BGP+LB+CNI",
      "Inline IPsec: strongSwan IKE",
      "Linux Networking (ES2K)"]),
    ("Hardware Hypervisor", Inches(4.5), Inches(1.3), Inches(4.1),
     ["Direct device presentation to VMs",
      "No software emulation on host CPU",
      "Presents virtio-net/blk/NVMe to guests",
      "PCIe hotplug for dynamic attach",
      "Container Dedicated Queues (CDQs)"]),
    ("Unique Capabilities", Inches(4.5), Inches(3.5), Inches(4.1),
     ["PSP Protocol (Google, E2200)",
      "QAT-derived LCE (crypto+compress)",
      "Multi-host mode: up to 4 servers",
      "512ns pacing resolution (E2200)",
      "Asymmetric crypto RSA/ECDHE (E2200)",
      "P4 eBPF target via TDI"]),
    ("Control Plane", Inches(8.9), Inches(1.3), Inches(4.1),
     ["P4Runtime for pipeline programming",
      "OpenConfig for IPsec/SA/SPD mgmt",
      "gNMI/gRPC transport",
      "OPI Security API (strongSwan)",
      "OVS + strongSwan simultaneous"]),
    ("E2200 Enhancements", Inches(8.9), Inches(3.5), Inches(4.1),
     ["24x Neoverse N2 cores",
      "400G throughput, PCIe Gen 5",
      "64M concurrent IPsec/PSP connections",
      "2M RDMA queue pairs, 1K VFs",
      "Falcon/Swift HW congestion control",
      "Converged mode: PCIe switch bridge"]),
]

for title, left, top, width, items in boxes:
    add_shape(slide, left, top, width, Inches(0.4), INTEL_BLUE, title,
              font_size=12, font_color=WHITE, bold=True)
    add_bullet_list(slide, left + Inches(0.1), top + Inches(0.45), width - Inches(0.2),
                    Inches(1.8), items, font_size=9, font_color=DARK_GRAY)


# ═══════════════════════════════════════════════════════════════
# SLIDE 10: NVIDIA-Specific Features
# ═══════════════════════════════════════════════════════════════
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide, WHITE)
add_rect(slide, Inches(0), Inches(0), SLIDE_W, Inches(1.0), NVIDIA_GREEN)
add_text_box(slide, Inches(0.5), Inches(0.15), Inches(12), Inches(0.5),
             "NVIDIA BlueField - Vendor-Specific Features", font_size=28, font_color=WHITE, bold=True)
add_text_box(slide, Inches(0.5), Inches(0.6), Inches(12), Inches(0.35),
             "BlueField-2 (ConnectX-6 Dx) / BlueField-3 (ConnectX-7 + DPA)",
             font_size=14, font_color=RGBColor(0xDD, 0xFF, 0xDD))

boxes = [
    ("ASAP2 eSwitch Engine", Inches(0.3), Inches(1.3), Inches(3.9),
     ["Embedded switch in switchdev mode",
      "Representor port model (uplink/PF/VF/SF)",
      "Fast path: bypass ARM entirely",
      "Slow path: via ARM representors",
      "OVS auto-translates to TC flower"]),
    ("DOCA SDK Ecosystem", Inches(0.3), Inches(3.5), Inches(3.9),
     ["20+ libraries: Flow, CT, RDMA, etc.",
      "DOCA Flow pipe types: Basic/LPM/ACL/Hash",
      "Async task/event Progress Engine",
      "Zero-copy doca_mmap + doca_buf",
      "DOCA microservices for K8s",
      "DOCA Platform on Kubernetes"]),
    ("Scalable Functions (SF)", Inches(4.5), Inches(1.3), Inches(4.1),
     ["Lightweight sub-functions (no SR-IOV)",
      "Own queues + parent PF capabilities",
      "Higher scale than VFs",
      "Co-exist with SR-IOV VFs",
      "Full representor offload support"]),
    ("DPA Cores (BF-3)", Inches(4.5), Inches(3.5), Inches(4.1),
     ["16 DPA cores, 256 concurrent threads",
      "Standard C toolchain programming",
      "Custom congestion control algos",
      "Dynamic loading at runtime",
      "Programmable Congestion Control (PCC)"]),
    ("Security Unique", Inches(8.9), Inches(1.3), Inches(4.1),
     ["MACsec 802.1AE at 400G line rate",
      "RegEx/DPI engine at 50Gb/s",
      "Suricata/Snort IDS/IPS acceleration",
      "IPsec FULL packet offload mode",
      "Application attestation (App Shield)"]),
    ("Storage/GPU Unique", Inches(8.9), Inches(3.5), Inches(4.1),
     ["GPUDirect Storage: NVMe->GPU (60GB/s)",
      "GPUDirect RDMA: GPU-to-GPU",
      "SNAP framework (NVMe + virtio-blk)",
      "HW erasure coding (BF-3 only)",
      "SmartSwitch DASH (SONiC integration)",
      "3 operating modes: DPU/NIC/SmartNIC"]),
]

for title, left, top, width, items in boxes:
    add_shape(slide, left, top, width, Inches(0.4), NVIDIA_GREEN, title,
              font_size=12, font_color=WHITE, bold=True)
    add_bullet_list(slide, left + Inches(0.1), top + Inches(0.45), width - Inches(0.2),
                    Inches(1.8), items, font_size=9, font_color=DARK_GRAY)


# ═══════════════════════════════════════════════════════════════
# SLIDE 11: AMD Pensando-Specific Features
# ═══════════════════════════════════════════════════════════════
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide, WHITE)
add_rect(slide, Inches(0), Inches(0), SLIDE_W, Inches(1.0), AMD_RED)
add_text_box(slide, Inches(0.5), Inches(0.15), Inches(12), Inches(0.5),
             "AMD Pensando - Vendor-Specific Features", font_size=28, font_color=WHITE, bold=True)
add_text_box(slide, Inches(0.5), Inches(0.6), Inches(12), Inches(0.35),
             "DSC-200 (Elba) / DSC3-400 (Salina) - Distributed Services Platform",
             font_size=14, font_color=RGBColor(0xFF, 0xCC, 0xCC))

boxes = [
    ("144 MPUs Software-in-Silicon", Inches(0.3), Inches(1.3), Inches(3.9),
     ["144 Match Processing Units @ 2GHz",
      "Packets move through parallel stages",
      "Zero-copy between pipeline stages",
      "4 pipelines: Ingress/Egress/RxDMA/TxDMA",
      "Timer events + async state transitions"]),
    ("PSM Management Platform", Inches(0.3), Inches(3.5), Inches(3.9),
     ["3-node HA quorum cluster",
      "Centralized policy for all DSCs",
      "REST APIs + Python bindings",
      "Distributed FW, IPsec, NAT, telemetry",
      "FortiSOAR + Aruba AFC integration",
      "AAA + flow logging + diagnostics"]),
    ("Enterprise Firewall", Inches(4.5), Inches(1.3), Inches(4.1),
     ["Full stateful firewall in HW pipeline",
      "Application Layer Gateway (ALG)",
      "64 million CT entries in hardware",
      "East-West micro-segmentation",
      "Security groups (cloud-native model)",
      "Isolated from host vulnerabilities"]),
    ("DDoS Protection", Inches(4.5), Inches(3.5), Inches(4.1),
     ["Packet-based DDoS at line rate",
      "TCP SYN flood protection",
      "Fragmentation attack defense",
      "Ping-of-Death (PoD) protection",
      "Flood protection (multiple vectors)"]),
    ("P4 SSDK", Inches(8.9), Inches(1.3), Inches(4.1),
     ["P4 compiler -> C APIs + gRPC protobuf",
      "Container-based dev environment",
      "DPU fast path + slow path emulation",
      "PCIe device emulation for testing",
      "CPU complex application framework",
      "Complete CI/CD pipeline support"]),
    ("Storage & Unique", Inches(8.9), Inches(3.5), Inches(4.1),
     ["SHA-3 hardware deduplication",
      "CRC-64/CRC-32 checksum acceleration",
      "IPFIX inline packet generation",
      "PCIe root complex mode",
      "CMB-rings (descriptor in DSC memory)",
      "1M LPM routes in P4 pipeline"]),
]

for title, left, top, width, items in boxes:
    add_shape(slide, left, top, width, Inches(0.4), AMD_RED, title,
              font_size=12, font_color=WHITE, bold=True)
    add_bullet_list(slide, left + Inches(0.1), top + Inches(0.45), width - Inches(0.2),
                    Inches(1.8), items, font_size=9, font_color=DARK_GRAY)


# ═══════════════════════════════════════════════════════════════
# SLIDE 12: Broadcom-Specific Features
# ═══════════════════════════════════════════════════════════════
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide, WHITE)
add_rect(slide, Inches(0), Inches(0), SLIDE_W, Inches(1.0), BCOM_RED)
add_text_box(slide, Inches(0.5), Inches(0.15), Inches(12), Inches(0.5),
             "Broadcom - Vendor-Specific Features", font_size=28, font_color=WHITE, bold=True)
add_text_box(slide, Inches(0.5), Inches(0.6), Inches(12), Inches(0.35),
             "Stingray BCM58800 (SoC) / Thor BCM957508 / Thor 2 BCM957608 (NIC)",
             font_size=14, font_color=RGBColor(0xFF, 0xCC, 0xCC))

boxes = [
    ("TruFlow CFA Engine", Inches(0.3), Inches(1.3), Inches(3.9),
     ["Configurable Flow Accelerator (HW)",
      "Driver-managed (not firmware)",
      "Higher flow update rates",
      "Multi-stage flow processing",
      "L2 context entries for chain refs",
      "Thread-safe rte_flow operations"]),
    ("Stingray SoC (BCM58800)", Inches(0.3), Inches(3.5), Inches(3.9),
     ["8x ARM A72 @ 3GHz + Linux",
      "100G crypto at line rate",
      "RAID hardware accelerator",
      "Erasure coding HW engine",
      "Deduplication HW accelerator",
      "NVMe-oF first 100G, >20M IOPS"]),
    ("Thor 2 (BCM957608)", Inches(4.5), Inches(1.3), Inches(4.1),
     ["5nm TSMC process",
      "400G with 112G PAM4 SerDes",
      "PCIe 5.0",
      "Inline 400G crypto (IPsec/TLS)",
      "NO embedded ARM cores (NIC-only)",
      "10ns hardware failure recovery"]),
    ("Unique Tunneling", Inches(4.5), Inches(3.5), Inches(4.1),
     ["STT (Stateless Transport Tunnel)",
      "IP-in-IP (RFC 2003)",
      "NVGRE (24-bit Virtual Subnet ID)",
      "VXLAN-GPE support",
      "Multi-stage VXLAN decap/encap",
      "Inner frame stateless offloads"]),
    ("Virtualization", Inches(8.9), Inches(1.3), Inches(4.1),
     ["VMware NetQueue support",
      "Xen Multiqueue",
      "KVM Multiqueue",
      "Microsoft Hyper-V VMQ",
      "Thor2: 2 or 4 host bandwidth split",
      "PTP IEEE 1588 timestamping"]),
    ("Programming Model", Inches(8.9), Inches(3.5), Inches(4.1),
     ["TC Flower offload interface",
      "OpenFlow via OVS integration",
      "DPDK rte_flow API (bnxt PMD)",
      "25 rte_flow actions supported",
      "18 rte_flow match patterns",
      "Custom interface option available"]),
]

for title, left, top, width, items in boxes:
    add_shape(slide, left, top, width, Inches(0.4), BCOM_RED, title,
              font_size=12, font_color=WHITE, bold=True)
    add_bullet_list(slide, left + Inches(0.1), top + Inches(0.45), width - Inches(0.2),
                    Inches(1.8), items, font_size=9, font_color=DARK_GRAY)


# ═══════════════════════════════════════════════════════════════
# SLIDE 13: Functions That MOVE to DPU
# ═══════════════════════════════════════════════════════════════
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide, WHITE)
slide_title(slide, "Leaf Switch -> DPU Migration: Functions That MOVE",
            "These functions migrate from the leaf switch to the DPU at each server")

data = [
    ["Function", "Current (Leaf Switch)", "Target (DPU)", "All Vendors?"],
    ["L2 Switching / Bridging", "MAC learning on switch ports", "eSwitch / P4 bridge domains", "YES"],
    ["VLAN Tagging", "802.1Q on switch trunk ports", "TC flower / P4 VLAN push/pop", "YES"],
    ["ACL Enforcement", "Switch port ACLs", "DPU inline ACL tables (millions)", "YES"],
    ["VXLAN/Geneve Overlay", "VTEP on leaf switch", "DPU hardware encap/decap", "YES"],
    ["Stateful Conn. Tracking", "Switch CT (limited)", "DPU HW CT (16M-64M entries)", "YES"],
    ["QoS Policing", "Per-port rate limiting", "Per-flow/VF rate limiting on DPU", "YES"],
    ["NAT (SNAT/DNAT)", "Centralized on switch", "Distributed per-server on DPU", "YES"],
    ["IPsec VPN Termination", "Appliance / switch module", "DPU inline crypto at line rate", "YES"],
    ["Micro-segmentation", "VLAN-based on switch", "Per-VM/container on DPU", "YES"],
    ["E-W Firewalling", "Hairpin through switch", "Inline at DPU (no hairpin)", "YES"],
    ["Traffic Mirroring/SPAN", "Switch SPAN port", "DPU remote mirror / pipe chain", "YES"],
    ["L4 Load Balancing", "Switch or appliance", "Distributed LB in DPU pipeline", "YES"],
    ["Telemetry / IPFIX", "sFlow/NetFlow sampling", "Per-flow counters at DPU", "YES"],
]

add_table(slide, Inches(0.2), Inches(1.15), Inches(12.9), Inches(6.0),
          len(data), 4, data,
          col_widths=[Inches(2.4), Inches(3.5), Inches(4.0), Inches(3.0)],
          header_color=HW_GREEN)


# ═══════════════════════════════════════════════════════════════
# SLIDE 14: Functions That STAY on Leaf Switch
# ═══════════════════════════════════════════════════════════════
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide, WHITE)
slide_title(slide, "Leaf Switch -> DPU Migration: Functions That STAY",
            "These functions remain on the physical leaf/ToR switch")

data = [
    ["Function", "Why It Stays on Leaf Switch", "DPU Limitation"],
    ["Physical Port Breakout", "IPU connects to switch, not end devices", "2-4 uplink ports only"],
    ["STP / RSTP", "Physical loop prevention on switch fabric", "DPU has no multi-port topology"],
    ["Inter-Rack Fabric Routing", "Fabric-level ECMP across racks", "DPU is per-server, not fabric-wide"],
    ["High-Radix Switching", "48+ port density for server connectivity", "DPU has 2-4 network ports"],
    ["Power over Ethernet", "Physical power delivery to devices", "Not applicable to DPU"],
    ["Fabric-Level BGP/OSPF", "Underlay routing protocol (spine-leaf)", "DPU handles overlay, not underlay"],
    ["DHCP Server", "Centralized IP assignment", "DPU does relay, not full server"],
    ["Fabric ECMP", "Multi-path across spine switches", "DPU ECMP is local to server uplinks"],
    ["ARP Suppression (Fabric)", "Fabric-wide ARP optimization", "DPU handles local ARP only"],
    ["MLAG / VPC (Multi-Chassis)", "Dual-homing across switch pairs", "DPU connects to one switch"],
]

add_table(slide, Inches(0.3), Inches(1.2), Inches(12.7), Inches(5.5),
          len(data), 3, data,
          col_widths=[Inches(3.0), Inches(5.0), Inches(4.7)],
          header_color=ACCENT_RED)


# ═══════════════════════════════════════════════════════════════
# SLIDE 15: Partial Migration Functions
# ═══════════════════════════════════════════════════════════════
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide, WHITE)
slide_title(slide, "Leaf Switch -> DPU Migration: Partially on Both",
            "Functions that run in software on DPU ARM cores (hybrid offload)")

data = [
    ["Function", "DPU Implementation", "Intel", "NVIDIA", "Pensando", "Broadcom"],
    ["BGP/OSPF Daemon", "FRR/Bird on ARM cores", "Bird on ARM", "FRR on ARM", "ARM cores", "Stingray ARM"],
    ["DHCP Relay", "Software on DPU ARM", "SW on ARM", "SW on ARM", "SW on ARM", "Stingray only"],
    ["DNS-Based Policies", "Software on DPU ARM", "SW on ARM", "SW on ARM", "SW on ARM", "Stingray only"],
    ["L7 Load Balancing", "ARM software + HW fast-path", "VPP on ARM", "DOCA Flow+ARM", "P4+ARM", "ARM (Stingray)"],
    ["IDS/IPS", "DPI + signature matching", "SW only", "HW DPI 50Gb/s", "SW on ARM", "SW (Stingray)"],
    ["Complex SFC", "Service function chaining", "P4 + ARM", "BNP multi-svc", "P4 + ARM", "ARM (Stingray)"],
    ["IGMP Snooping", "Multicast group management", "SW on ARM", "SW on ARM", "SW on ARM", "SW (Stingray)"],
]

add_table(slide, Inches(0.2), Inches(1.15), Inches(12.9), Inches(4.5),
          len(data), 6, data,
          col_widths=[Inches(1.8), Inches(2.6), Inches(2.1), Inches(2.1), Inches(2.1), Inches(2.1)],
          header_color=PARTIAL_ORANGE)

add_text_box(slide, Inches(0.5), Inches(5.9), Inches(12), Inches(0.4),
             "Key Insight: NVIDIA has a hardware advantage for IDS/IPS with its RegEx/DPI engine (50Gb/s). "
             "Pensando's 144 MPUs can implement more complex stateful logic at line rate than other vendors. "
             "Broadcom Thor/Thor2 cannot run software functions (no ARM cores).",
             font_size=11, font_color=DARK_GRAY)


# ═══════════════════════════════════════════════════════════════
# SLIDE 16: Per-Vendor Migration Matrix
# ═══════════════════════════════════════════════════════════════
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide, WHITE)
slide_title(slide, "Per-Vendor Migration Capability Matrix",
            "Color: Green=HW Offload | Yellow=SW on ARM | Orange=Partial | Red=Not Available")

functions = [
    ("L2 Switching", "HW", "HW", "HW", "HW"),
    ("VLAN Push/Pop", "HW", "HW", "HW", "HW"),
    ("ACL Enforcement", "HW", "HW", "HW", "HW"),
    ("VXLAN Overlay", "HW", "HW", "HW", "HW"),
    ("Connection Tracking", "HW", "HW", "HW(64M)", "HW"),
    ("QoS Policing", "HW", "HW", "HW", "HW"),
    ("NAT", "HW", "HW", "HW", "HW"),
    ("IPsec Termination", "HW(64M)", "HW(400G)", "HW", "HW(400G)"),
    ("Micro-segmentation", "HW", "HW", "HW+PSM", "HW"),
    ("E-W Firewall", "HW", "HW", "HW+ALG", "SW*"),
    ("L4 Load Balancing", "HW", "HW", "HW", "SW*"),
    ("Traffic Mirror", "HW", "HW", "HW", "HW"),
    ("Telemetry/IPFIX", "HW+SW", "HW+SW", "HW IPFIX", "HW"),
    ("BGP/OSPF", "SW", "SW", "SW", "SW*"),
    ("IDS/IPS", "N/A", "HW DPI", "SW", "N/A"),
    ("DDoS Protection", "N/A", "SW", "HW", "N/A"),
    ("MACsec", "N/A", "HW(BF3)", "N/A", "N/A"),
    ("TLS Offload", "HW", "HW", "HW", "HW"),
    ("NVMe-oF", "HW", "HW SNAP", "HW", "HW*"),
]

y_start = Inches(1.2)
row_h = Inches(0.28)
col_x = [Inches(0.3), Inches(3.0), Inches(5.3), Inches(7.6), Inches(9.9)]
col_w = [Inches(2.5), Inches(2.2), Inches(2.2), Inches(2.2), Inches(2.2)]

headers = ["Function", "Intel IPU", "NVIDIA BF", "AMD Pensando", "Broadcom"]
for i, (x, w, h) in enumerate(zip(col_x, col_w, headers)):
    add_shape(slide, x, y_start, w, Inches(0.3), ACCENT_BLUE, h,
              font_size=11, font_color=WHITE, bold=True)

def migration_color(val):
    v = val.upper()
    if v.startswith("HW"):
        return HW_GREEN
    elif v.startswith("SW"):
        return SW_YELLOW
    elif v.startswith("N/A"):
        return NO_RED
    return PARTIAL_ORANGE

for idx, (feat, intel, nvidia, pensando, bcom) in enumerate(functions):
    y = y_start + Inches(0.32) + idx * row_h
    bg = LIGHT_GRAY if idx % 2 == 0 else WHITE
    add_shape(slide, col_x[0], y, col_w[0], row_h, bg, feat,
              font_size=9, font_color=DARK_GRAY, alignment=PP_ALIGN.LEFT)
    for ci, val in enumerate([intel, nvidia, pensando, bcom]):
        c = migration_color(val)
        fc = WHITE if val.upper() != "N/A" else WHITE
        add_shape(slide, col_x[ci + 1], y, col_w[ci + 1], row_h, c, val,
                  font_size=9, font_color=fc)

add_text_box(slide, Inches(0.3), Inches(7.0), Inches(12), Inches(0.3),
             "* Broadcom: Stingray (SW on ARM) for stateful features; Thor2 is NIC-only (no ARM, hardware flow offload only)",
             font_size=9, font_color=DARK_GRAY)


# ═══════════════════════════════════════════════════════════════
# SLIDE 17: Common Abstraction Architecture
# ═══════════════════════════════════════════════════════════════
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide, WHITE)
slide_title(slide, "Common Abstraction Layer Architecture",
            "Vendor-agnostic orchestration layer for unified DPU management")

# Top: Orchestration Layer
add_shape(slide, Inches(2.5), Inches(1.3), Inches(8.3), Inches(0.7),
          ACCENT_PURPLE, "Orchestration Layer (Vendor-Agnostic Controller)",
          font_size=16, font_color=WHITE, bold=True)

# Arrow down
add_shape(slide, Inches(6.2), Inches(2.05), Inches(0.9), Inches(0.35),
          MED_GRAY, "v", font_size=14, font_color=DARK_GRAY)

# Abstraction API boxes
apis = [
    ("FlowManager", "CT, ACL, NAT, Tunnel", Inches(0.5)),
    ("SecurityManager", "IPsec, FW, Micro-seg", Inches(2.8)),
    ("StorageManager", "NVMe-oF, Encrypt, Compress", Inches(5.1)),
    ("TelemetryManager", "Stats, Counters, Mirror", Inches(7.4)),
    ("DeviceManager", "SR-IOV, vDPA, Lifecycle", Inches(9.7)),
]
for name, desc, left in apis:
    add_shape(slide, left, Inches(2.5), Inches(2.1), Inches(0.5), ACCENT_BLUE, name,
              font_size=11, font_color=WHITE, bold=True)
    add_text_box(slide, left, Inches(3.0), Inches(2.1), Inches(0.3), desc,
                 font_size=9, font_color=DARK_GRAY, alignment=PP_ALIGN.CENTER)

# Common Abstraction API bar
add_shape(slide, Inches(0.5), Inches(3.4), Inches(11.3), Inches(0.5),
          RGBColor(0x55, 0x55, 0x88), "Common Abstraction API (gRPC / REST / P4Runtime)",
          font_size=14, font_color=WHITE, bold=True)

# Arrow down
add_shape(slide, Inches(6.2), Inches(3.95), Inches(0.9), Inches(0.35),
          MED_GRAY, "v", font_size=14, font_color=DARK_GRAY)

# Vendor SDK boxes
vendor_sdks = [
    ("Intel IPDK\nP4 / TDI / SPDK", INTEL_BLUE, Inches(0.8)),
    ("NVIDIA DOCA\nFlow / CT / SNAP", NVIDIA_GREEN, Inches(3.8)),
    ("AMD SSDK\nP4 / PSM / ionic", AMD_RED, Inches(6.8)),
    ("Broadcom\nTruFlow / bnxt", BCOM_RED, Inches(9.8)),
]
for label, color, left in vendor_sdks:
    add_shape(slide, left, Inches(4.4), Inches(2.5), Inches(0.9), color, label,
              font_size=12, font_color=WHITE, bold=True)

# Arrow down
add_shape(slide, Inches(6.2), Inches(5.4), Inches(0.9), Inches(0.35),
          MED_GRAY, "v", font_size=14, font_color=DARK_GRAY)

# Hardware bar
add_shape(slide, Inches(0.5), Inches(5.8), Inches(11.3), Inches(0.5),
          DARK_GRAY, "DPU Hardware: FXP | eSwitch+DPA | MPU Pipeline | CFA",
          font_size=14, font_color=WHITE, bold=True)

# Key benefits on the right
add_text_box(slide, Inches(0.5), Inches(6.5), Inches(12), Inches(0.8),
             "Benefits: Single control plane for multi-vendor DPU fleet | Consistent policy model across vendors | "
             "Vendor-specific optimizations via plugin architecture | Gradual vendor migration without rewrite",
             font_size=11, font_color=DARK_GRAY)


# ═══════════════════════════════════════════════════════════════
# SLIDE 18: Common API Surface
# ═══════════════════════════════════════════════════════════════
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide, WHITE)
slide_title(slide, "Common API Surface Design",
            "Abstraction API mapping to vendor-specific implementations")

data = [
    ["Abstraction API", "Operation", "Intel (IPDK)", "NVIDIA (DOCA)", "Pensando (SSDK)", "Broadcom"],
    ["FlowManager", "add_flow(match, action)", "P4Runtime table", "DOCA Flow pipe", "P4 table entry", "rte_flow rule"],
    ["FlowManager", "add_ct_entry(5-tuple)", "P4 CT table", "DOCA Flow CT", "HW CT (64M)", "TruFlow CT"],
    ["FlowManager", "add_tunnel(type, params)", "P4 VXLAN recipe", "tunnel_key set", "P4 encap prog", "VXLAN encap"],
    ["FlowManager", "add_acl(priority, rule)", "P4 WCM table", "ACL pipe entry", "P4 ACL table", "CFA ACL"],
    ["FlowManager", "add_nat(type, mapping)", "P4 NAT action", "CT nat action", "P4 NAT rewrite", "addr modify"],
    ["SecurityMgr", "add_ipsec_sa(params)", "OpenConfig SA", "DOCA IPsec SA", "PSM IPsec cfg", "HW crypto cfg"],
    ["SecurityMgr", "add_fw_rule(rule)", "P4 FW recipe", "DOCA Flow drop", "PSM FW policy", "TC drop rule"],
    ["SecurityMgr", "add_microseg(policy)", "CT+ACL combo", "Flow+ACL pipe", "PSM microseg", "OVS+ACL"],
    ["StorageMgr", "create_nvmeof(target)", "SPDK NVMe-oF", "NVMe SNAP cfg", "NVMe-oF HW", "NVMe-oF SW"],
    ["StorageMgr", "enable_encryption(dev)", "QAT inline", "AES-XTS cfg", "AES-XTS HW", "Crypto engine"],
    ["TelemetryMgr", "get_flow_stats(id)", "P4 counter", "DOCA counter", "P4 statistics", "rte_flow count"],
    ["TelemetryMgr", "add_mirror(port, dest)", "P4 mirror", "pipe chain", "P4 mirror", "sample action"],
    ["DeviceMgr", "create_vf(params)", "SR-IOV VF", "VF or SF", "ionic VF", "SR-IOV VF"],
    ["DeviceMgr", "enable_vdpa(vf)", "vDPA cfg", "DOCA vDPA", "pds_vdpa", "N/A (Thor2)"],
]

add_table(slide, Inches(0.1), Inches(1.1), Inches(13.1), Inches(6.2),
          len(data), 6, data,
          col_widths=[Inches(1.5), Inches(2.3), Inches(2.3), Inches(2.3), Inches(2.3), Inches(2.4)])


# ═══════════════════════════════════════════════════════════════
# SLIDE 19: Phase 1 - Foundation
# ═══════════════════════════════════════════════════════════════
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide, WHITE)
add_rect(slide, Inches(0), Inches(0), SLIDE_W, Inches(1.0), ACCENT_BLUE)
add_text_box(slide, Inches(0.5), Inches(0.15), Inches(10), Inches(0.5),
             "Phase 1: Foundation (Months 1-3)", font_size=28, font_color=WHITE, bold=True)
add_shape(slide, Inches(10.5), Inches(0.2), Inches(2.5), Inches(0.6),
          HW_GREEN, "HIGHEST MATURITY", font_size=12, font_color=WHITE, bold=True)

features_p1 = [
    ("OVS Offload + Connection Tracking", "Most mature feature across all vendors. Foundation for all overlay networking. "
     "Intel: P4-OVS | NVIDIA: ASAP2 | Pensando: P4 pipeline | Broadcom: TruFlow/TC"),
    ("Basic ACLs (Stateless)", "L2/L3/L4 packet filtering rules. "
     "All vendors support millions of ACL entries in hardware. Start with stateless before stateful."),
    ("VXLAN Tunnel Encap/Decap", "Overlay network termination at DPU. Replaces VTEP function on leaf switch. "
     "Hardware offload available on all four vendors."),
    ("SR-IOV Setup & VF Management", "Virtual Function creation and assignment for VM/container networking. "
     "Intel: up to 1K VFs | NVIDIA: 126 VFs + SFs | Pensando: ionic VF | Broadcom: SR-IOV"),
    ("Basic Telemetry (Flow Counters)", "Per-flow packet/byte counters. Foundation for monitoring and troubleshooting. "
     "All vendors provide hardware counter support."),
    ("Device Lifecycle Management", "DPU initialization, firmware management, health monitoring. "
     "Build the DeviceManager abstraction first."),
]

y = Inches(1.3)
for title, desc in features_p1:
    add_shape(slide, Inches(0.5), y, Inches(4.0), Inches(0.35), ACCENT_BLUE, title,
              font_size=11, font_color=WHITE, bold=True, alignment=PP_ALIGN.LEFT)
    add_text_box(slide, Inches(4.7), y, Inches(8.3), Inches(0.7), desc,
                 font_size=10, font_color=DARK_GRAY)
    y += Inches(0.9)

add_text_box(slide, Inches(0.5), Inches(6.7), Inches(12), Inches(0.5),
             "Rationale: These are the most tested, production-proven features across all vendors. "
             "They form the baseline for all subsequent phases and are prerequisite for overlay networking.",
             font_size=11, font_color=RGBColor(0x55, 0x55, 0x88), bold=True)


# ═══════════════════════════════════════════════════════════════
# SLIDE 20: Phase 2 - Security & Routing
# ═══════════════════════════════════════════════════════════════
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide, WHITE)
add_rect(slide, Inches(0), Inches(0), SLIDE_W, Inches(1.0), ACCENT_ORANGE)
add_text_box(slide, Inches(0.5), Inches(0.15), Inches(10), Inches(0.5),
             "Phase 2: Security & Routing (Months 4-6)", font_size=28, font_color=WHITE, bold=True)
add_shape(slide, Inches(10.5), Inches(0.2), Inches(2.5), Inches(0.6),
          ACCENT_ORANGE, "HIGH VALUE", font_size=12, font_color=WHITE, bold=True)

features_p2 = [
    ("IPsec Inline Offload", "Encrypt/decrypt at line rate without host CPU involvement. "
     "Intel: strongSwan IKE + HW crypto | NVIDIA: full packet offload | Pensando: inline | Broadcom: HW crypto"),
    ("NAT Offload (SNAT/DNAT)", "Distributed NAT replacing centralized gateway. "
     "Critical for K8s NodePort and cloud networking. All vendors support in hardware."),
    ("Stateful Firewall + CT", "Connection-aware firewall rules with hardware CT. "
     "Pensando leads with 64M entries + ALG. NVIDIA has distributed FW. Intel has FW recipe."),
    ("QoS Policing & Rate Limiting", "Per-flow/VF traffic shaping. RFC 2697/2698 metering. "
     "Intel: 512ns pacing (E2200) | NVIDIA: per-VF rate | Pensando: Rx/Tx policers"),
    ("L3 Routing + ECMP", "Distributed routing at DPU level. Run FRR/Bird on ARM cores. "
     "Hardware forwarding plane with software control plane on all vendors."),
    ("Micro-segmentation Policies", "Per-VM/container security isolation. "
     "Pensando: PSM-managed | NVIDIA: flow-based | Intel: CT+ACL | Broadcom: OVS"),
]

y = Inches(1.3)
for title, desc in features_p2:
    add_shape(slide, Inches(0.5), y, Inches(4.0), Inches(0.35), ACCENT_ORANGE, title,
              font_size=11, font_color=WHITE, bold=True, alignment=PP_ALIGN.LEFT)
    add_text_box(slide, Inches(4.7), y, Inches(8.3), Inches(0.7), desc,
                 font_size=10, font_color=DARK_GRAY)
    y += Inches(0.9)

add_text_box(slide, Inches(0.5), Inches(6.7), Inches(12), Inches(0.5),
             "Rationale: Security offload provides the highest ROI after basic networking. "
             "IPsec and firewall offload free significant host CPU resources and enable zero-trust architecture.",
             font_size=11, font_color=RGBColor(0x88, 0x55, 0x00), bold=True)


# ═══════════════════════════════════════════════════════════════
# SLIDE 21: Phase 3 - Storage & Advanced
# ═══════════════════════════════════════════════════════════════
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide, WHITE)
add_rect(slide, Inches(0), Inches(0), SLIDE_W, Inches(1.0), ACCENT_PURPLE)
add_text_box(slide, Inches(0.5), Inches(0.15), Inches(10), Inches(0.5),
             "Phase 3: Storage & Advanced (Months 7-9)", font_size=28, font_color=WHITE, bold=True)
add_shape(slide, Inches(10.5), Inches(0.2), Inches(2.5), Inches(0.6),
          ACCENT_PURPLE, "COMPLEX", font_size=12, font_color=WHITE, bold=True)

features_p3 = [
    ("NVMe-oF Target Offload", "Present remote storage as local NVMe to host. "
     "Intel: SPDK NVMe-oF | NVIDIA: NVMe SNAP (18M IOPS) | Pensando: NVMe-oF HW | Broadcom: 20M+ IOPS"),
    ("Data-at-Rest Encryption", "AES-XTS inline encryption for storage. "
     "All vendors support hardware AES-XTS at line rate. Transparent to host applications."),
    ("Compression Offload", "Hardware compress/decompress for storage efficiency. "
     "Intel: ZStandard (QAT) | NVIDIA: Deflate/LZ4 | Pensando: HW engine | Broadcom: Stingray HW"),
    ("vDPA / Live Migration", "VM migration with hardware-accelerated data paths. "
     "Intel: vDPA + SW relay | NVIDIA: 320% throughput gain | Pensando: pds_vdpa | Broadcom: Stingray only"),
    ("Advanced Telemetry", "IPFIX export, traffic mirroring, deep flow analytics. "
     "Pensando: inline IPFIX generation | Intel: P4 mirror | NVIDIA: pipe chain mirror"),
]

y = Inches(1.3)
for title, desc in features_p3:
    add_shape(slide, Inches(0.5), y, Inches(4.0), Inches(0.35), ACCENT_PURPLE, title,
              font_size=11, font_color=WHITE, bold=True, alignment=PP_ALIGN.LEFT)
    add_text_box(slide, Inches(4.7), y, Inches(8.3), Inches(0.7), desc,
                 font_size=10, font_color=DARK_GRAY)
    y += Inches(0.9)

add_text_box(slide, Inches(0.5), Inches(6.2), Inches(12), Inches(0.5),
             "Rationale: Storage offload provides massive host CPU savings but requires careful testing. "
             "Live migration is complex and vendor-specific. Advanced telemetry builds on Phase 1 counters.",
             font_size=11, font_color=RGBColor(0x55, 0x33, 0x88), bold=True)


# ═══════════════════════════════════════════════════════════════
# SLIDE 22: Phase 4 - Vendor-Specific Optimization
# ═══════════════════════════════════════════════════════════════
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide, WHITE)
add_rect(slide, Inches(0), Inches(0), SLIDE_W, Inches(1.0), DARK_GRAY)
add_text_box(slide, Inches(0.5), Inches(0.15), Inches(10), Inches(0.5),
             "Phase 4: Optimization & Vendor-Specific (Months 10-12)",
             font_size=28, font_color=WHITE, bold=True)
add_shape(slide, Inches(10.5), Inches(0.2), Inches(2.5), Inches(0.6),
          RGBColor(0x88, 0x44, 0x00), "DIFFERENTIATED", font_size=12, font_color=WHITE, bold=True)

# Per-vendor optimization columns
vendor_opts = [
    ("Intel Optimizations", INTEL_BLUE, Inches(0.3), [
        "Custom P4 FXP pipelines",
        "Multi-host mode (4 servers)",
        "PSP protocol deployment",
        "CDQs for K8s pod networking",
        "Hardware hypervisor tuning",
        "Falcon/Swift congestion ctrl",
    ]),
    ("NVIDIA Optimizations", NVIDIA_GREEN, Inches(3.4), [
        "DPA core custom programs",
        "Programmable Congestion Ctrl",
        "GPUDirect Storage paths",
        "Suricata/Snort IDS on DPI",
        "MACsec 802.1AE deployment",
        "SmartSwitch DASH integration",
    ]),
    ("Pensando Optimizations", AMD_RED, Inches(6.5), [
        "PSM cluster HA deployment",
        "DDoS protection policies",
        "ALG firewall rules",
        "SHA-3 dedup for storage",
        "Custom MPU P4 programs",
        "IPFIX inline telemetry",
    ]),
    ("Broadcom Optimizations", BCOM_RED, Inches(9.6), [
        "TruFlow CFA flow tuning",
        "Thor2 400G inline crypto",
        "RAID HW accel (Stingray)",
        "Dedup engine (Stingray)",
        "Multi-host bandwidth split",
        "PTP 1588 timestamping",
    ]),
]

for title, color, left, items in vendor_opts:
    add_shape(slide, left, Inches(1.3), Inches(2.8), Inches(0.45), color, title,
              font_size=12, font_color=WHITE, bold=True)
    add_bullet_list(slide, left + Inches(0.1), Inches(1.85), Inches(2.7), Inches(3.0),
                    items, font_size=10, font_color=DARK_GRAY)

# Common Phase 4 items
add_text_box(slide, Inches(0.5), Inches(4.5), Inches(12), Inches(0.4),
             "Common Phase 4 Tasks (All Vendors):", font_size=14,
             font_color=DARK_GRAY, bold=True)
common_p4 = [
    "TLS offload for application traffic encryption",
    "Custom application-specific P4/DOCA/TruFlow programs",
    "Performance benchmarking and optimization across vendors",
    "Failover and HA testing for DPU infrastructure",
    "Integration with existing SDN controllers and orchestration platforms",
]
add_bullet_list(slide, Inches(0.5), Inches(4.9), Inches(12), Inches(2.5),
                common_p4, font_size=11, font_color=DARK_GRAY)


# ═══════════════════════════════════════════════════════════════
# SLIDE 23: Summary & Recommendations
# ═══════════════════════════════════════════════════════════════
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide, WHITE)
slide_title(slide, "Summary & Recommendations")

# Key findings
sections = [
    ("Common Ground (14 features)", HW_GREEN, Inches(1.3), [
        "All 4 vendors support: OVS offload, CT, ACLs, NAT, VXLAN, IPsec, TLS, QoS, LB, SR-IOV, vDPA, NVMe-oF, AES-XTS, Compression",
        "These 14 features form the vendor-agnostic baseline for the common abstraction layer",
        "Phase 1 + Phase 2 covers 80% of leaf switch function migration using only common features",
    ]),
    ("Vendor Selection Guidance", ACCENT_BLUE, Inches(3.0), [
        "NVIDIA BlueField: Best ecosystem (DOCA SDK), strongest security (MACsec, DPI, IDS), GPUDirect for AI workloads",
        "AMD Pensando: Best HW pipeline depth (64M CT, 144 MPUs), enterprise firewall (ALG, DDoS), centralized PSM management",
        "Intel IPU: Best programmability (P4 FXP), multi-host, hardware hypervisor, strongest cloud/hyperscaler alignment",
        "Broadcom: Thor2 for 400G NIC-only deployments; Stingray for full SoC with storage (RAID, dedup) but aging platform",
    ]),
    ("Migration Strategy", ACCENT_ORANGE, Inches(5.0), [
        "Build abstraction layer first (FlowManager, SecurityManager, StorageManager, TelemetryManager, DeviceManager)",
        "Phase 1-2 (6 months): Migrate 13 leaf switch functions to DPU using common features across all vendors",
        "Phase 3-4 (6 months): Add storage offload, vendor-specific optimizations, and advanced features",
        "Leaf switch simplifies to basic L2/L3 fabric forwarder - all tenant networking moves to DPU",
    ]),
]

for title, color, top, items in sections:
    add_shape(slide, Inches(0.3), top, Inches(3.5), Inches(0.4), color, title,
              font_size=13, font_color=WHITE, bold=True)
    add_bullet_list(slide, Inches(0.3), top + Inches(0.45), Inches(12.5), Inches(1.5),
                    items, font_size=10, font_color=DARK_GRAY)


# ═══════════════════════════════════════════════════════════════
# Save
# ═══════════════════════════════════════════════════════════════
output_path = os.path.join(os.path.dirname(os.path.abspath(__file__)), "dpu_vendor_analysis.pptx")
prs.save(output_path)
print(f"Presentation saved to: {output_path}")
print(f"Total slides: {len(prs.slides)}")
