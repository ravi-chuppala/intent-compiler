package intent

import (
	"fmt"
	"log"

	"github.com/ravi/intent-compiler/pkg/bridge"
	"github.com/ravi/intent-compiler/pkg/model"
)

// Compiler is the top-level orchestrator that takes intents, compiles them into
// executable plans, and optionally applies them to DPU hardware via vendor bridges.
type Compiler struct {
	parser   *Parser
	mapper   *Mapper
	planner  *Planner
	registry *bridge.Registry
	catalog  *model.FeatureCatalog
	logger   *log.Logger
}

func NewCompiler(
	registry *bridge.Registry,
	catalog *model.FeatureCatalog,
	currentPhase model.Phase,
	logger *log.Logger,
) *Compiler {
	return &Compiler{
		parser:   NewParser(),
		mapper:   NewMapper(catalog),
		planner:  NewPlanner(catalog, currentPhase),
		registry: registry,
		catalog:  catalog,
		logger:   logger,
	}
}

// CompileResult holds the result of compiling an intent.
type CompileResult struct {
	Intent *model.Intent
	Plan   *Plan
	Error  error
}

// Compile parses an intent file and produces an execution plan (dry-run).
func (c *Compiler) Compile(intentData []byte, device model.DPUDevice) (*CompileResult, error) {
	intent, err := c.parser.Parse(intentData)
	if err != nil {
		return nil, fmt.Errorf("parse: %w", err)
	}

	// Get the vendor bridge to check capabilities
	b, err := c.registry.Get(device.Vendor)
	if err != nil {
		return nil, fmt.Errorf("no bridge for vendor %q: %w", device.Vendor, err)
	}

	// Map intent to operations
	ops, err := c.mapper.MapIntent(intent, device)
	if err != nil {
		return nil, fmt.Errorf("map: %w", err)
	}

	// Build plan with phase and capability validation
	plan, err := c.planner.BuildPlan(intent.Metadata.Name, ops, b.Capabilities())
	if err != nil {
		return &CompileResult{Intent: intent, Plan: plan, Error: err}, nil
	}

	return &CompileResult{Intent: intent, Plan: plan}, nil
}

// Apply compiles and then executes the plan on the DPU hardware.
func (c *Compiler) Apply(intentData []byte, device model.DPUDevice) (*CompileResult, error) {
	result, err := c.Compile(intentData, device)
	if err != nil {
		return nil, err
	}
	if result.Error != nil {
		return result, result.Error
	}

	b, err := c.registry.Get(device.Vendor)
	if err != nil {
		return nil, fmt.Errorf("no bridge for vendor %q: %w", device.Vendor, err)
	}

	c.logger.Printf("applying plan %q (%d operations) to device %s",
		result.Plan.IntentName, len(result.Plan.Operations), device.ID)

	for i, op := range result.Plan.Operations {
		c.logger.Printf("  executing operation [%d/%d]: %s %s",
			i+1, len(result.Plan.Operations), op.Feature, op.Action)

		if err := c.executeOperation(b, op); err != nil {
			return result, fmt.Errorf("operation [%d] %s failed: %w", i+1, op.Feature, err)
		}
	}

	c.logger.Printf("plan %q applied successfully", result.Plan.IntentName)
	return result, nil
}

// executeOperation dispatches a single operation to the appropriate bridge method.
func (c *Compiler) executeOperation(b bridge.Bridge, op Operation) error {
	switch op.Feature {
	// Networking
	case model.FeatureOVSOffload:
		if cfg, ok := op.Config.(bridge.OVSConfig); ok {
			return b.ConfigureOVSOffload(cfg)
		}
	case model.FeatureVXLAN, model.FeatureGRE, model.FeatureGeneve:
		if cfg, ok := op.Config.(bridge.TunnelConfig); ok {
			return b.ConfigureTunnel(cfg)
		}
	case model.FeatureACL:
		if rules, ok := op.Config.([]bridge.ACLRule); ok {
			return b.ConfigureACL(rules)
		}
	case model.FeatureNAT:
		if cfg, ok := op.Config.(bridge.NATConfig); ok {
			return b.ConfigureNAT(cfg)
		}
	case model.FeatureQoS:
		if cfg, ok := op.Config.(bridge.QoSConfig); ok {
			return b.ConfigureQoS(cfg)
		}

	// Security
	case model.FeatureIPsec:
		if cfg, ok := op.Config.(bridge.IPsecConfig); ok {
			return b.ConfigureIPsec(cfg)
		}
	case model.FeatureFirewall:
		if rules, ok := op.Config.([]bridge.FirewallRule); ok {
			return b.ConfigureFirewall(rules)
		}
	case model.FeatureMACsec:
		if cfg, ok := op.Config.(bridge.MACsecConfig); ok {
			return b.ConfigureMACsec(cfg)
		}

	// Storage
	case model.FeatureNVMeoF:
		if cfg, ok := op.Config.(bridge.NVMeoFConfig); ok {
			return b.ConfigureNVMeoF(cfg)
		}
	case model.FeatureVirtioBlk:
		if cfg, ok := op.Config.(bridge.VirtioBlkConfig); ok {
			return b.ConfigureVirtioBlk(cfg)
		}
	case model.FeatureCompression:
		if cfg, ok := op.Config.(bridge.CompressionConfig); ok {
			return b.ConfigureCompression(cfg)
		}

	// Virtualization
	case model.FeatureSRIOV:
		if cfg, ok := op.Config.(bridge.SRIOVConfig); ok {
			return b.ConfigureSRIOV(cfg)
		}

	// Telemetry
	case model.FeatureSFlow, model.FeatureFlowCounters:
		if cfg, ok := op.Config.(bridge.TelemetryConfig); ok {
			return b.ConfigureTelemetry(cfg)
		}

	// Features that are enable-only (no config payload)
	case model.FeatureConntrack, model.FeatureMicroSeg, model.FeatureTLS,
		model.FeatureRSS, model.FeatureECMP, model.FeatureSecureBoot,
		model.FeatureRoCE, model.FeatureChecksum, model.FeatureTSO,
		model.FeaturePTP:
		c.logger.Printf("  feature %s: enabled (no config payload)", op.Feature)
		return nil

	default:
		return fmt.Errorf("no bridge dispatch for feature %q", op.Feature)
	}

	return nil
}
