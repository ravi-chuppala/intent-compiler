package nvidia

import (
	"log"

	"github.com/ravi/intent-compiler/pkg/bridge"
	"github.com/ravi/intent-compiler/pkg/model"
)

// Bridge implements the vendor bridge for NVIDIA BlueField DPU (BF2/BF3).
// Uses DOCA SDK: ASAP2 for OVS offload, SNAP for storage, RXP for DPI, GPUDirect for AI/ML.
type Bridge struct {
	device   model.DPUDevice
	docaAddr string // DOCA gRPC endpoint
	logger   *log.Logger
}

func New(device model.DPUDevice, docaAddr string, logger *log.Logger) *Bridge {
	return &Bridge{
		device:   device,
		docaAddr: docaAddr,
		logger:   logger,
	}
}

func (b *Bridge) Vendor() model.Vendor { return model.VendorNvidia }

func (b *Bridge) Discover() (*model.DeviceInfo, error) {
	b.logger.Printf("[nvidia] discovering device %s at %s", b.device.ID, b.device.Address)
	return &model.DeviceInfo{
		Device:       b.device,
		ARMCores:     16,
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
		// Phase 4 (NVIDIA unique capabilities)
		model.FeatureL4LB, model.FeatureDPI, model.FeatureINT, model.FeatureScalableFn,
	}
}

func (b *Bridge) ConfigureOVSOffload(cfg bridge.OVSConfig) error {
	b.logger.Printf("[nvidia] configuring OVS offload via ASAP2 on %s", b.device.ID)
	b.logger.Printf("[nvidia]   bridge=%s conntrack=%v nat=%v", cfg.BridgeName, cfg.EnableConntrack, cfg.EnableNAT)
	// NVIDIA ASAP2: first packet -> OVS userspace on DPU ARM -> rule installed in eSwitch hardware
	// Subsequent packets of same flow handled entirely in ConnectX eSwitch at line rate
	// In production:
	// 1. Configure OVS with DPDK + representor ports for each VF/SF
	// 2. TC-flower rules offloaded to eSwitch hardware
	// 3. Connection tracking via kernel tc-ct offload
	return nil
}

func (b *Bridge) ConfigureTunnel(cfg bridge.TunnelConfig) error {
	b.logger.Printf("[nvidia] configuring %s tunnel via ASAP2 eSwitch: local=%s remote=%s vni=%d",
		cfg.Type, cfg.LocalIP, cfg.RemoteIP, cfg.VNI)
	// In production: TC-flower + tunnel_key set actions offloaded to eSwitch
	return nil
}

func (b *Bridge) ConfigureACL(rules []bridge.ACLRule) error {
	b.logger.Printf("[nvidia] configuring %d ACL rules via TC-flower eSwitch offload", len(rules))
	for i, r := range rules {
		b.logger.Printf("[nvidia]   rule[%d]: prio=%d dir=%s src=%s dst=%s action=%s",
			i, r.Priority, r.Direction, r.SrcIP, r.DstIP, r.Action)
	}
	return nil
}

func (b *Bridge) ConfigureNAT(cfg bridge.NATConfig) error {
	b.logger.Printf("[nvidia] configuring %s NAT via eSwitch: ext=%s int=%s", cfg.Type, cfg.ExternalIP, cfg.InternalIP)
	// In production: NAT offloaded alongside conntrack in eSwitch pipeline
	return nil
}

func (b *Bridge) ConfigureQoS(cfg bridge.QoSConfig) error {
	b.logger.Printf("[nvidia] configuring QoS via eSwitch: rate=%dMbps burst=%dKB queue=%d",
		cfg.MaxRateMbps, cfg.BurstSizeKB, cfg.PriorityQueue)
	return nil
}

func (b *Bridge) ConfigureIPsec(cfg bridge.IPsecConfig) error {
	b.logger.Printf("[nvidia] configuring inline IPsec via DOCA IPsec: cipher=%s mode=%s", cfg.Cipher, cfg.Mode)
	b.logger.Printf("[nvidia]   local=%s remote=%s direction=%s", cfg.LocalIP, cfg.RemoteIP, cfg.Direction)
	// In production: DOCA IPsec API configures ConnectX crypto engines for inline processing
	return nil
}

func (b *Bridge) ConfigureFirewall(rules []bridge.FirewallRule) error {
	b.logger.Printf("[nvidia] configuring %d firewall rules via DOCA Flow + CT", len(rules))
	// In production: DOCA Flow API programs eSwitch pipeline with stateful rules
	return nil
}

func (b *Bridge) ConfigureMACsec(cfg bridge.MACsecConfig) error {
	b.logger.Printf("[nvidia] configuring MACsec on %s: cipher=%s enabled=%v",
		cfg.Interface, cfg.CipherSuite, cfg.Enabled)
	// BF3 supports hardware MACsec; BF2 does not
	return nil
}

func (b *Bridge) ConfigureNVMeoF(cfg bridge.NVMeoFConfig) error {
	b.logger.Printf("[nvidia] configuring NVMe-oF via SNAP: target=%s:%d nqn=%s transport=%s",
		cfg.TargetIP, cfg.TargetPort, cfg.NQN, cfg.Transport)
	// NVIDIA SNAP: presents emulated NVMe/virtio devices to host — fully transparent
	// Host sees standard PCIe NVMe device, no special driver needed
	// In production: SNAP daemon on ARM cores manages emulated devices
	return nil
}

func (b *Bridge) ConfigureVirtioBlk(cfg bridge.VirtioBlkConfig) error {
	b.logger.Printf("[nvidia] configuring virtio-blk via SNAP: device=%s backend=%s",
		cfg.DeviceName, cfg.BackendType)
	// SNAP virtio-blk emulation — composable infrastructure
	return nil
}

func (b *Bridge) ConfigureCompression(cfg bridge.CompressionConfig) error {
	b.logger.Printf("[nvidia] configuring compression on BF3: algo=%s level=%d inline=%v",
		cfg.Algorithm, cfg.Level, cfg.Inline)
	// BF3 has dedicated hardware compression/decompression engines
	return nil
}

func (b *Bridge) ConfigureSRIOV(cfg bridge.SRIOVConfig) error {
	b.logger.Printf("[nvidia] configuring SR-IOV: numVFs=%d trust=%v spoofCheck=%v",
		cfg.NumVFs, cfg.TrustMode, cfg.SpoofCheck)
	// NVIDIA supports up to 1024 VFs + Scalable Functions (SFs) as lightweight alternative
	return nil
}

func (b *Bridge) ConfigureTelemetry(cfg bridge.TelemetryConfig) error {
	b.logger.Printf("[nvidia] configuring telemetry: sflow=%v rate=%d collector=%s:%d ptp=%v",
		cfg.SFlowEnabled, cfg.SFlowRate, cfg.CollectorIP, cfg.CollectorPort, cfg.PTPEnabled)
	// Hardware port mirroring and sampling + per-flow counters from eSwitch
	return nil
}

func (b *Bridge) Status() (*model.DeviceStatus, error) {
	b.logger.Printf("[nvidia] querying status of %s", b.device.ID)
	return &model.DeviceStatus{
		DeviceID: b.device.ID,
		Online:   true,
		Healthy:  true,
	}, nil
}

func (b *Bridge) Reset() error {
	b.logger.Printf("[nvidia] resetting device %s", b.device.ID)
	// In production: reload BFB image, restart DOCA services, flush eSwitch rules
	return nil
}
