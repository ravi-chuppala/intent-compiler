package amd

import (
	"fmt"
	"log"

	"github.com/ravi/intent-compiler/pkg/bridge"
	"github.com/ravi/intent-compiler/pkg/model"
)

// Bridge implements the vendor bridge for AMD Pensando DSC (Elba/Naples).
// Fully P4-programmable ASIC pipeline with memory-mapped flow tables supporting millions of flows.
// Centrally managed via PSM (Policy and Services Manager).
type Bridge struct {
	device     model.DPUDevice
	psmEndpoint string
	logger     *log.Logger
}

func New(device model.DPUDevice, psmEndpoint string, logger *log.Logger) *Bridge {
	return &Bridge{
		device:      device,
		psmEndpoint: psmEndpoint,
		logger:      logger,
	}
}

func (b *Bridge) Vendor() model.Vendor { return model.VendorAMD }

func (b *Bridge) Discover() (*model.DeviceInfo, error) {
	b.logger.Printf("[amd] discovering device %s at %s", b.device.ID, b.device.Address)
	return &model.DeviceInfo{
		Device:       b.device,
		ARMCores:     4,
		MaxSpeed:     "200G",
		PCIeGen:      4,
		Capabilities: b.Capabilities(),
	}, nil
}

func (b *Bridge) Capabilities() []model.FeatureID {
	return []model.FeatureID{
		// Phase 1
		model.FeatureSFlow, model.FeatureFlowCounters, model.FeaturePTP,
		model.FeatureIPsec, model.FeatureTLS, model.FeatureMACsec, model.FeatureSecureBoot,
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
	b.logger.Printf("[amd] configuring OVS offload via P4 ASIC pipeline on %s", b.device.ID)
	b.logger.Printf("[amd]   bridge=%s conntrack=%v nat=%v", cfg.BridgeName, cfg.EnableConntrack, cfg.EnableNAT)
	// AMD Pensando: full vSwitch implemented as P4 program in ASIC pipeline
	// No software vSwitch needed — entire datapath runs in P4 hardware
	// In production:
	// 1. P4 vSwitch program compiled via p4c-pensando
	// 2. Loaded onto DSC via PSM or penctl
	// 3. Flow tables populated via HAL (Hardware Abstraction Layer)
	return nil
}

func (b *Bridge) ConfigureTunnel(cfg bridge.TunnelConfig) error {
	b.logger.Printf("[amd] configuring %s tunnel via P4 pipeline: local=%s remote=%s vni=%d",
		cfg.Type, cfg.LocalIP, cfg.RemoteIP, cfg.VNI)
	// Any tunnel type can be implemented in P4 — not limited to fixed-function types
	return nil
}

func (b *Bridge) ConfigureACL(rules []bridge.ACLRule) error {
	b.logger.Printf("[amd] configuring %d ACL rules in P4 pipeline (very large table capacity)", len(rules))
	// AMD Pensando: memory-mapped flow tables support millions of entries
	for i, r := range rules {
		b.logger.Printf("[amd]   rule[%d]: prio=%d dir=%s src=%s dst=%s action=%s",
			i, r.Priority, r.Direction, r.SrcIP, r.DstIP, r.Action)
	}
	return nil
}

func (b *Bridge) ConfigureNAT(cfg bridge.NATConfig) error {
	b.logger.Printf("[amd] configuring %s NAT via P4 pipeline: ext=%s int=%s", cfg.Type, cfg.ExternalIP, cfg.InternalIP)
	return nil
}

func (b *Bridge) ConfigureQoS(cfg bridge.QoSConfig) error {
	b.logger.Printf("[amd] configuring QoS in P4 hardware: rate=%dMbps burst=%dKB queue=%d",
		cfg.MaxRateMbps, cfg.BurstSizeKB, cfg.PriorityQueue)
	return nil
}

func (b *Bridge) ConfigureIPsec(cfg bridge.IPsecConfig) error {
	b.logger.Printf("[amd] configuring inline IPsec via dedicated crypto engines: cipher=%s mode=%s",
		cfg.Cipher, cfg.Mode)
	b.logger.Printf("[amd]   local=%s remote=%s direction=%s", cfg.LocalIP, cfg.RemoteIP, cfg.Direction)
	// AMD Pensando: unified hardware engines — crypto accessible from P4 pipeline
	// Can chain operations: decrypt -> route -> re-encrypt in single hardware pass
	return nil
}

func (b *Bridge) ConfigureFirewall(rules []bridge.FirewallRule) error {
	b.logger.Printf("[amd] configuring %d firewall rules — native stateful firewall in P4", len(rules))
	// P4 pipeline natively implements stateful firewall — core Pensando design principle
	return nil
}

func (b *Bridge) ConfigureMACsec(cfg bridge.MACsecConfig) error {
	b.logger.Printf("[amd] configuring MACsec on %s: cipher=%s enabled=%v",
		cfg.Interface, cfg.CipherSuite, cfg.Enabled)
	// Naples generation supports MACsec
	return nil
}

func (b *Bridge) ConfigureNVMeoF(cfg bridge.NVMeoFConfig) error {
	b.logger.Printf("[amd] configuring NVMe-oF via ARM cores: target=%s:%d nqn=%s transport=%s",
		cfg.TargetIP, cfg.TargetPort, cfg.NQN, cfg.Transport)
	// AMD Pensando: NVMe-oF runs on ARM cores (software-based, less mature than Intel HW engine)
	return fmt.Errorf("amd pensando NVMe-oF support is limited to ARM software — consider Intel IPU for storage-heavy workloads")
}

func (b *Bridge) ConfigureVirtioBlk(cfg bridge.VirtioBlkConfig) error {
	b.logger.Printf("[amd] configuring virtio-blk hardware emulation: device=%s backend=%s",
		cfg.DeviceName, cfg.BackendType)
	return nil
}

func (b *Bridge) ConfigureCompression(cfg bridge.CompressionConfig) error {
	b.logger.Printf("[amd] configuring compression via HW engine: algo=%s level=%d",
		cfg.Algorithm, cfg.Level)
	return nil
}

func (b *Bridge) ConfigureSRIOV(cfg bridge.SRIOVConfig) error {
	b.logger.Printf("[amd] configuring SR-IOV: numVFs=%d trust=%v spoofCheck=%v",
		cfg.NumVFs, cfg.TrustMode, cfg.SpoofCheck)
	return nil
}

func (b *Bridge) ConfigureTelemetry(cfg bridge.TelemetryConfig) error {
	b.logger.Printf("[amd] configuring telemetry via P4 pipeline: sflow=%v rate=%d collector=%s:%d",
		cfg.SFlowEnabled, cfg.SFlowRate, cfg.CollectorIP, cfg.CollectorPort)
	// P4 counters provide deep per-flow visibility; INT programmable via P4
	return nil
}

func (b *Bridge) Status() (*model.DeviceStatus, error) {
	b.logger.Printf("[amd] querying status of %s", b.device.ID)
	return &model.DeviceStatus{
		DeviceID: b.device.ID,
		Online:   true,
		Healthy:  true,
	}, nil
}

func (b *Bridge) Reset() error {
	b.logger.Printf("[amd] resetting device %s", b.device.ID)
	// In production: reload P4 program, flush flow tables, restart HAL
	return nil
}
