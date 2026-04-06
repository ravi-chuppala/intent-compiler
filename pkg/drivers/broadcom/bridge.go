package broadcom

import (
	"log"

	"github.com/ravi/intent-compiler/pkg/bridge"
	"github.com/ravi/intent-compiler/pkg/model"
)

// Bridge implements the vendor bridge for Broadcom Thor (BCM5760X).
// Uses TruFlow engine with DASH/SONiC native integration.
// Unique vertical integration: Tomahawk leaf switch + Thor DPU on same SONiC stack.
type Bridge struct {
	device        model.DPUDevice
	sonicEndpoint string // SONiC/DASH API endpoint
	logger        *log.Logger
}

func New(device model.DPUDevice, sonicEndpoint string, logger *log.Logger) *Bridge {
	return &Bridge{
		device:        device,
		sonicEndpoint: sonicEndpoint,
		logger:        logger,
	}
}

func (b *Bridge) Vendor() model.Vendor { return model.VendorBroadcom }

func (b *Bridge) Discover() (*model.DeviceInfo, error) {
	b.logger.Printf("[broadcom] discovering device %s at %s", b.device.ID, b.device.Address)
	return &model.DeviceInfo{
		Device:       b.device,
		ARMCores:     8,
		MaxSpeed:     "400G",
		PCIeGen:      5,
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
		model.FeatureL4LB,
	}
}

func (b *Bridge) ConfigureOVSOffload(cfg bridge.OVSConfig) error {
	b.logger.Printf("[broadcom] configuring OVS offload via TruFlow/TC-flower on %s", b.device.ID)
	b.logger.Printf("[broadcom]   bridge=%s conntrack=%v nat=%v", cfg.BridgeName, cfg.EnableConntrack, cfg.EnableNAT)
	// Broadcom TruFlow: table-driven flow processing engine
	// In production:
	// 1. TC-flower rules programmed via kernel offload path
	// 2. TruFlow API for advanced flow table programming
	// 3. DASH integration for SONiC-managed environments
	return nil
}

func (b *Bridge) ConfigureTunnel(cfg bridge.TunnelConfig) error {
	b.logger.Printf("[broadcom] configuring %s tunnel via TruFlow: local=%s remote=%s vni=%d",
		cfg.Type, cfg.LocalIP, cfg.RemoteIP, cfg.VNI)
	return nil
}

func (b *Bridge) ConfigureACL(rules []bridge.ACLRule) error {
	b.logger.Printf("[broadcom] configuring %d ACL rules via hardware TCAM", len(rules))
	for i, r := range rules {
		b.logger.Printf("[broadcom]   rule[%d]: prio=%d dir=%s src=%s dst=%s action=%s",
			i, r.Priority, r.Direction, r.SrcIP, r.DstIP, r.Action)
	}
	return nil
}

func (b *Bridge) ConfigureNAT(cfg bridge.NATConfig) error {
	b.logger.Printf("[broadcom] configuring %s NAT via TruFlow: ext=%s int=%s",
		cfg.Type, cfg.ExternalIP, cfg.InternalIP)
	return nil
}

func (b *Bridge) ConfigureQoS(cfg bridge.QoSConfig) error {
	b.logger.Printf("[broadcom] configuring QoS: rate=%dMbps burst=%dKB queue=%d",
		cfg.MaxRateMbps, cfg.BurstSizeKB, cfg.PriorityQueue)
	return nil
}

func (b *Bridge) ConfigureIPsec(cfg bridge.IPsecConfig) error {
	b.logger.Printf("[broadcom] configuring inline IPsec: cipher=%s mode=%s", cfg.Cipher, cfg.Mode)
	b.logger.Printf("[broadcom]   local=%s remote=%s direction=%s", cfg.LocalIP, cfg.RemoteIP, cfg.Direction)
	// Broadcom crypto engines tightly coupled with datapath — inline without latency penalty
	return nil
}

func (b *Bridge) ConfigureFirewall(rules []bridge.FirewallRule) error {
	b.logger.Printf("[broadcom] configuring %d firewall rules via TruFlow + CT", len(rules))
	return nil
}

func (b *Bridge) ConfigureMACsec(cfg bridge.MACsecConfig) error {
	b.logger.Printf("[broadcom] configuring MACsec on %s: cipher=%s enabled=%v",
		cfg.Interface, cfg.CipherSuite, cfg.Enabled)
	// Broadcom supports MACsec across all generations — unique strength
	return nil
}

func (b *Bridge) ConfigureNVMeoF(cfg bridge.NVMeoFConfig) error {
	b.logger.Printf("[broadcom] configuring NVMe-oF (HW-assisted): target=%s:%d nqn=%s transport=%s",
		cfg.TargetIP, cfg.TargetPort, cfg.NQN, cfg.Transport)
	return nil
}

func (b *Bridge) ConfigureVirtioBlk(cfg bridge.VirtioBlkConfig) error {
	b.logger.Printf("[broadcom] configuring virtio-blk (Thor HW): device=%s backend=%s",
		cfg.DeviceName, cfg.BackendType)
	return nil
}

func (b *Bridge) ConfigureCompression(cfg bridge.CompressionConfig) error {
	b.logger.Printf("[broadcom] configuring compression via HW engine: algo=%s level=%d",
		cfg.Algorithm, cfg.Level)
	return nil
}

func (b *Bridge) ConfigureSRIOV(cfg bridge.SRIOVConfig) error {
	b.logger.Printf("[broadcom] configuring SR-IOV: numVFs=%d trust=%v spoofCheck=%v",
		cfg.NumVFs, cfg.TrustMode, cfg.SpoofCheck)
	return nil
}

func (b *Bridge) ConfigureTelemetry(cfg bridge.TelemetryConfig) error {
	b.logger.Printf("[broadcom] configuring telemetry: sflow=%v rate=%d collector=%s:%d ptp=%v",
		cfg.SFlowEnabled, cfg.SFlowRate, cfg.CollectorIP, cfg.CollectorPort, cfg.PTPEnabled)
	// SONiC telemetry integration — end-to-end visibility from NIC to ToR to spine
	return nil
}

func (b *Bridge) Status() (*model.DeviceStatus, error) {
	b.logger.Printf("[broadcom] querying status of %s", b.device.ID)
	return &model.DeviceStatus{
		DeviceID: b.device.ID,
		Online:   true,
		Healthy:  true,
	}, nil
}

func (b *Bridge) Reset() error {
	b.logger.Printf("[broadcom] resetting device %s", b.device.ID)
	// In production: flush TruFlow tables, restart bnxt driver, re-sync DASH state
	return nil
}
