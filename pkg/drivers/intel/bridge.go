package intel

import (
	"fmt"
	"log"

	"github.com/ravi/intent-compiler/pkg/bridge"
	"github.com/ravi/intent-compiler/pkg/model"
)

// Bridge implements the vendor bridge for Intel IPU (Mount Evans / E2100 / E2000).
// Uses IPDK ecosystem: P4 programmable pipeline, QAT crypto+compression, dedicated NVMe-oF engine.
type Bridge struct {
	device  model.DPUDevice
	ipdkAddr string // infrap4d gRPC endpoint
	p4Program string
	logger  *log.Logger
}

func New(device model.DPUDevice, ipdkAddr, p4Program string, logger *log.Logger) *Bridge {
	return &Bridge{
		device:    device,
		ipdkAddr:  ipdkAddr,
		p4Program: p4Program,
		logger:    logger,
	}
}

func (b *Bridge) Vendor() model.Vendor { return model.VendorIntel }

func (b *Bridge) Discover() (*model.DeviceInfo, error) {
	b.logger.Printf("[intel] discovering device %s at %s", b.device.ID, b.device.Address)
	return &model.DeviceInfo{
		Device:       b.device,
		ARMCores:     8,
		MaxSpeed:     "200G",
		PCIeGen:      4,
		Capabilities: b.Capabilities(),
	}, nil
}

func (b *Bridge) Capabilities() []model.FeatureID {
	return []model.FeatureID{
		// Phase 1
		model.FeatureSFlow, model.FeatureFlowCounters, model.FeaturePTP,
		model.FeatureIPsec, model.FeatureTLS, model.FeatureSecureBoot,
		model.FeatureACL, model.FeatureRSS,
		model.FeatureRoCE, model.FeatureChecksum, model.FeatureTSO,
		// Phase 2
		model.FeatureOVSOffload, model.FeatureConntrack, model.FeatureNAT,
		model.FeatureVXLAN, model.FeatureGRE, model.FeatureGeneve,
		model.FeatureQoS, model.FeatureECMP,
		model.FeatureFirewall, model.FeatureMicroSeg,
		// Phase 3
		model.FeatureNVMeoF, model.FeatureVirtioBlk, model.FeatureCompression,
		model.FeatureStorageEncrypt, model.FeatureSRIOV, model.FeatureVirtioNet,
		model.FeatureLiveMigration, model.FeatureVDPA,
		// Phase 4
		model.FeatureL4LB, model.FeatureINT,
	}
}

func (b *Bridge) ConfigureOVSOffload(cfg bridge.OVSConfig) error {
	b.logger.Printf("[intel] configuring OVS offload via IPDK P4 pipeline on %s", b.device.ID)
	b.logger.Printf("[intel]   bridge=%s conntrack=%v nat=%v", cfg.BridgeName, cfg.EnableConntrack, cfg.EnableNAT)
	// In production: compile P4 program, load via infrap4d, populate TDI tables
	// 1. p4c compile ovs_offload.p4 -> target IPU backend
	// 2. infrap4d load compiled binary
	// 3. TDI gRPC: populate match-action tables for bridge ports
	return nil
}

func (b *Bridge) ConfigureTunnel(cfg bridge.TunnelConfig) error {
	b.logger.Printf("[intel] configuring %s tunnel via P4: local=%s remote=%s vni=%d",
		cfg.Type, cfg.LocalIP, cfg.RemoteIP, cfg.VNI)
	// In production: add tunnel encap/decap entries to P4 match-action tables via TDI
	return nil
}

func (b *Bridge) ConfigureACL(rules []bridge.ACLRule) error {
	b.logger.Printf("[intel] configuring %d ACL rules via P4 match-action tables", len(rules))
	// In production: populate P4 ACL table entries via TDI gRPC
	for i, r := range rules {
		b.logger.Printf("[intel]   rule[%d]: prio=%d dir=%s src=%s dst=%s action=%s",
			i, r.Priority, r.Direction, r.SrcIP, r.DstIP, r.Action)
	}
	return nil
}

func (b *Bridge) ConfigureNAT(cfg bridge.NATConfig) error {
	b.logger.Printf("[intel] configuring %s NAT via P4: ext=%s int=%s", cfg.Type, cfg.ExternalIP, cfg.InternalIP)
	// In production: add NAT rewrite rules to P4 pipeline via TDI
	return nil
}

func (b *Bridge) ConfigureQoS(cfg bridge.QoSConfig) error {
	b.logger.Printf("[intel] configuring QoS: rate=%dMbps burst=%dKB queue=%d",
		cfg.MaxRateMbps, cfg.BurstSizeKB, cfg.PriorityQueue)
	// In production: configure scheduling and metering in NIC datapath via TC-flower offload
	return nil
}

func (b *Bridge) ConfigureIPsec(cfg bridge.IPsecConfig) error {
	b.logger.Printf("[intel] configuring inline IPsec via crypto engines: cipher=%s mode=%s", cfg.Cipher, cfg.Mode)
	b.logger.Printf("[intel]   local=%s remote=%s direction=%s", cfg.LocalIP, cfg.RemoteIP, cfg.Direction)
	// In production: configure inline IPsec via kernel xfrm offload or IPDK crypto recipe
	// Intel supports both inline and lookaside (QAT) crypto co-existence
	return nil
}

func (b *Bridge) ConfigureFirewall(rules []bridge.FirewallRule) error {
	b.logger.Printf("[intel] configuring %d firewall rules via P4 + conntrack", len(rules))
	// In production: combine P4 ACL tables with hardware conntrack state tables
	return nil
}

func (b *Bridge) ConfigureMACsec(cfg bridge.MACsecConfig) error {
	return fmt.Errorf("intel IPU does not support MACsec offload")
}

func (b *Bridge) ConfigureNVMeoF(cfg bridge.NVMeoFConfig) error {
	b.logger.Printf("[intel] configuring NVMe-oF via dedicated HW engine: target=%s:%d nqn=%s transport=%s",
		cfg.TargetIP, cfg.TargetPort, cfg.NQN, cfg.Transport)
	// Intel unique: Mount Evans has a fixed-function NVMe-oF target offload engine
	// No ARM CPU cycles consumed — deterministic latency under load
	// In production: configure via IPDK storage recipe (SPDK-based)
	return nil
}

func (b *Bridge) ConfigureVirtioBlk(cfg bridge.VirtioBlkConfig) error {
	b.logger.Printf("[intel] configuring virtio-blk HW emulation: device=%s backend=%s",
		cfg.DeviceName, cfg.BackendType)
	// In production: IPU presents virtio-blk device to host via VFIO/vDPA path
	return nil
}

func (b *Bridge) ConfigureCompression(cfg bridge.CompressionConfig) error {
	b.logger.Printf("[intel] configuring compression via QAT: algo=%s level=%d inline=%v",
		cfg.Algorithm, cfg.Level, cfg.Inline)
	// Intel unique: Integrated QAT IP block provides deflate/LZ4/LZ4s/zstd acceleration
	return nil
}

func (b *Bridge) ConfigureSRIOV(cfg bridge.SRIOVConfig) error {
	b.logger.Printf("[intel] configuring SR-IOV: numVFs=%d trust=%v spoofCheck=%v",
		cfg.NumVFs, cfg.TrustMode, cfg.SpoofCheck)
	return nil
}

func (b *Bridge) ConfigureTelemetry(cfg bridge.TelemetryConfig) error {
	b.logger.Printf("[intel] configuring telemetry: sflow=%v rate=%d collector=%s:%d ptp=%v",
		cfg.SFlowEnabled, cfg.SFlowRate, cfg.CollectorIP, cfg.CollectorPort, cfg.PTPEnabled)
	// In production: sFlow agent on ARM cores with hardware sampling triggers
	// Per-flow counters from P4 pipeline match-action tables
	return nil
}

func (b *Bridge) Status() (*model.DeviceStatus, error) {
	b.logger.Printf("[intel] querying status of %s", b.device.ID)
	return &model.DeviceStatus{
		DeviceID: b.device.ID,
		Online:   true,
		Healthy:  true,
	}, nil
}

func (b *Bridge) Reset() error {
	b.logger.Printf("[intel] resetting device %s", b.device.ID)
	// In production: reload P4 program, flush tables, restart infrap4d
	return nil
}
