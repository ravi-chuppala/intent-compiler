package test

import (
	"testing"

	"github.com/ravi/intent-compiler/internal/logger"
	"github.com/ravi/intent-compiler/pkg/bridge"
	"github.com/ravi/intent-compiler/pkg/intent"
	"github.com/ravi/intent-compiler/pkg/model"
	"github.com/ravi/intent-compiler/pkg/phase"
	intelBridge "github.com/ravi/intent-compiler/pkg/drivers/intel"
	nvidiaBridge "github.com/ravi/intent-compiler/pkg/drivers/nvidia"
	amdBridge "github.com/ravi/intent-compiler/pkg/drivers/amd"
	broadcomBridge "github.com/ravi/intent-compiler/pkg/drivers/broadcom"
)

func setupTestRegistry(t *testing.T) (*bridge.Registry, *model.FeatureCatalog) {
	t.Helper()
	l := logger.New("[test]")
	reg := bridge.NewRegistry()
	catalog := model.NewFeatureCatalog()

	devices := map[model.Vendor]model.DPUDevice{
		model.VendorIntel:    {ID: "test-intel", Vendor: model.VendorIntel, Host: "test-host"},
		model.VendorNvidia:   {ID: "test-nvidia", Vendor: model.VendorNvidia, Host: "test-host"},
		model.VendorAMD:      {ID: "test-amd", Vendor: model.VendorAMD, Host: "test-host"},
		model.VendorBroadcom: {ID: "test-broadcom", Vendor: model.VendorBroadcom, Host: "test-host"},
	}

	if err := reg.Register(intelBridge.New(devices[model.VendorIntel], "", "", l)); err != nil {
		t.Fatal(err)
	}
	if err := reg.Register(nvidiaBridge.New(devices[model.VendorNvidia], "", l)); err != nil {
		t.Fatal(err)
	}
	if err := reg.Register(amdBridge.New(devices[model.VendorAMD], "", l)); err != nil {
		t.Fatal(err)
	}
	if err := reg.Register(broadcomBridge.New(devices[model.VendorBroadcom], "", l)); err != nil {
		t.Fatal(err)
	}

	return reg, catalog
}

func TestFeatureCatalog(t *testing.T) {
	catalog := model.NewFeatureCatalog()

	t.Run("all features registered", func(t *testing.T) {
		if len(catalog.Features) < 30 {
			t.Errorf("expected at least 30 features, got %d", len(catalog.Features))
		}
	})

	t.Run("phase1 features", func(t *testing.T) {
		p1 := catalog.GetByPhase(model.Phase1)
		if len(p1) < 10 {
			t.Errorf("expected at least 10 Phase 1 features, got %d", len(p1))
		}
	})

	t.Run("all vendors support IPsec", func(t *testing.T) {
		for _, v := range model.AllVendors {
			if !catalog.SupportsFeature(v, model.FeatureIPsec) {
				t.Errorf("expected %s to support IPsec", v)
			}
		}
	})

	t.Run("only nvidia supports DPI", func(t *testing.T) {
		if !catalog.SupportsFeature(model.VendorNvidia, model.FeatureDPI) {
			t.Error("expected nvidia to support DPI")
		}
		if catalog.SupportsFeature(model.VendorIntel, model.FeatureDPI) {
			t.Error("expected intel NOT to support DPI")
		}
	})

	t.Run("only nvidia supports scalable functions", func(t *testing.T) {
		if !catalog.SupportsFeature(model.VendorNvidia, model.FeatureScalableFn) {
			t.Error("expected nvidia to support ScalableFn")
		}
		if catalog.SupportsFeature(model.VendorAMD, model.FeatureScalableFn) {
			t.Error("expected amd NOT to support ScalableFn")
		}
	})

	t.Run("intel does not support MACsec", func(t *testing.T) {
		if catalog.SupportsFeature(model.VendorIntel, model.FeatureMACsec) {
			t.Error("expected intel NOT to support MACsec")
		}
	})
}

func TestBridgeRegistry(t *testing.T) {
	reg, _ := setupTestRegistry(t)

	t.Run("all vendors registered", func(t *testing.T) {
		vendors := reg.Vendors()
		if len(vendors) != 4 {
			t.Errorf("expected 4 vendors, got %d", len(vendors))
		}
	})

	t.Run("get specific vendor", func(t *testing.T) {
		b, err := reg.Get(model.VendorNvidia)
		if err != nil {
			t.Fatal(err)
		}
		if b.Vendor() != model.VendorNvidia {
			t.Errorf("expected nvidia, got %s", b.Vendor())
		}
	})

	t.Run("unknown vendor returns error", func(t *testing.T) {
		_, err := reg.Get(model.Vendor("unknown"))
		if err == nil {
			t.Error("expected error for unknown vendor")
		}
	})

	t.Run("duplicate registration fails", func(t *testing.T) {
		l := logger.New("[test]")
		dev := model.DPUDevice{ID: "dupe", Vendor: model.VendorNvidia}
		err := reg.Register(nvidiaBridge.New(dev, "", l))
		if err == nil {
			t.Error("expected error for duplicate registration")
		}
	})
}

func TestIntentParserAndMapper(t *testing.T) {
	_, catalog := setupTestRegistry(t)
	parser := intent.NewParser()
	mapper := intent.NewMapper(catalog)

	t.Run("parse security intent", func(t *testing.T) {
		yaml := []byte(`
kind: SecurityIntent
metadata:
  name: test-encrypt
spec:
  action: encrypt
  method: ipsec
  cipher: aes-gcm-256
`)
		i, err := parser.Parse(yaml)
		if err != nil {
			t.Fatal(err)
		}
		if i.Kind != model.IntentSecurity {
			t.Errorf("expected SecurityIntent, got %s", i.Kind)
		}
		if i.Spec.Cipher != "aes-gcm-256" {
			t.Errorf("expected aes-gcm-256, got %s", i.Spec.Cipher)
		}
	})

	t.Run("parse networking intent", func(t *testing.T) {
		yaml := []byte(`
kind: NetworkingIntent
metadata:
  name: test-vswitch
spec:
  action: offload-vswitch
  features:
    - ovs-datapath
    - connection-tracking
`)
		i, err := parser.Parse(yaml)
		if err != nil {
			t.Fatal(err)
		}
		if len(i.Spec.Features) != 2 {
			t.Errorf("expected 2 features, got %d", len(i.Spec.Features))
		}
	})

	t.Run("map ipsec intent to operations", func(t *testing.T) {
		yaml := []byte(`
kind: SecurityIntent
metadata:
  name: test-ipsec
spec:
  action: encrypt
  method: ipsec
  cipher: aes-gcm-256
`)
		i, err := parser.Parse(yaml)
		if err != nil {
			t.Fatal(err)
		}

		device := model.DPUDevice{ID: "test-dev", Vendor: model.VendorNvidia}
		ops, err := mapper.MapIntent(i, device)
		if err != nil {
			t.Fatal(err)
		}
		if len(ops) != 1 {
			t.Fatalf("expected 1 operation, got %d", len(ops))
		}
		if ops[0].Feature != model.FeatureIPsec {
			t.Errorf("expected FeatureIPsec, got %s", ops[0].Feature)
		}
		if ops[0].Phase != model.Phase1 {
			t.Errorf("expected Phase1, got %d", ops[0].Phase)
		}
	})

	t.Run("map vswitch intent to multiple operations", func(t *testing.T) {
		yaml := []byte(`
kind: NetworkingIntent
metadata:
  name: test-ovs
spec:
  action: offload-vswitch
  features:
    - ovs-datapath
    - connection-tracking
    - nat
  tunnels:
    - type: vxlan
      vni: 100
      local_ip: 10.0.1.1
      remote_ip: 10.0.1.2
`)
		i, err := parser.Parse(yaml)
		if err != nil {
			t.Fatal(err)
		}

		device := model.DPUDevice{ID: "test-dev", Vendor: model.VendorIntel}
		ops, err := mapper.MapIntent(i, device)
		if err != nil {
			t.Fatal(err)
		}
		// OVS offload + tunnel + conntrack = 3 ops
		if len(ops) < 3 {
			t.Errorf("expected at least 3 operations, got %d", len(ops))
		}
	})

	t.Run("invalid intent returns error", func(t *testing.T) {
		yaml := []byte(`
kind: ""
spec:
  action: ""
`)
		_, err := parser.Parse(yaml)
		if err == nil {
			t.Error("expected error for empty kind")
		}
	})
}

func TestPlannerPhaseGating(t *testing.T) {
	_, catalog := setupTestRegistry(t)

	t.Run("phase1 blocks phase2 features", func(t *testing.T) {
		planner := intent.NewPlanner(catalog, model.Phase1)
		ops := []intent.Operation{
			{Feature: model.FeatureIPsec, Phase: model.Phase1, Category: model.CategorySecurity,
				Action: "configure", DeviceID: "test", Vendor: model.VendorNvidia},
			{Feature: model.FeatureOVSOffload, Phase: model.Phase2, Category: model.CategoryNetworking,
				Action: "configure", DeviceID: "test", Vendor: model.VendorNvidia},
		}

		nvidiaB, _ := bridge.NewRegistry(), model.NewFeatureCatalog()
		_ = nvidiaB
		caps := []model.FeatureID{model.FeatureIPsec, model.FeatureOVSOffload}

		plan, err := planner.BuildPlan("test-plan", ops, caps)
		if err != nil {
			t.Fatal(err)
		}
		if len(plan.Operations) != 1 {
			t.Errorf("expected 1 allowed operation, got %d", len(plan.Operations))
		}
		if plan.Operations[0].Feature != model.FeatureIPsec {
			t.Errorf("expected IPsec to pass, got %s", plan.Operations[0].Feature)
		}
		if len(plan.Warnings) != 1 {
			t.Errorf("expected 1 warning for blocked OVS, got %d", len(plan.Warnings))
		}
	})

	t.Run("phase2 allows phase1 and phase2", func(t *testing.T) {
		planner := intent.NewPlanner(catalog, model.Phase2)
		ops := []intent.Operation{
			{Feature: model.FeatureIPsec, Phase: model.Phase1, Category: model.CategorySecurity,
				Action: "configure", DeviceID: "test", Vendor: model.VendorNvidia},
			{Feature: model.FeatureOVSOffload, Phase: model.Phase2, Category: model.CategoryNetworking,
				Action: "configure", DeviceID: "test", Vendor: model.VendorNvidia},
		}
		caps := []model.FeatureID{model.FeatureIPsec, model.FeatureOVSOffload}

		plan, err := planner.BuildPlan("test-plan", ops, caps)
		if err != nil {
			t.Fatal(err)
		}
		if len(plan.Operations) != 2 {
			t.Errorf("expected 2 operations, got %d", len(plan.Operations))
		}
	})

	t.Run("unsupported feature generates warning", func(t *testing.T) {
		planner := intent.NewPlanner(catalog, model.Phase4)
		ops := []intent.Operation{
			{Feature: model.FeatureDPI, Phase: model.Phase4, Category: model.CategorySecurity,
				Action: "configure", DeviceID: "test", Vendor: model.VendorIntel},
		}
		// Intel does NOT support DPI
		caps := []model.FeatureID{model.FeatureIPsec}

		plan, _ := planner.BuildPlan("test-plan", ops, caps)
		if len(plan.Warnings) == 0 {
			t.Error("expected warning for unsupported DPI on Intel")
		}
	})
}

func TestPhaseManager(t *testing.T) {
	t.Run("initial phase", func(t *testing.T) {
		mgr := phase.NewManager(model.Phase1)
		if mgr.Current() != model.Phase1 {
			t.Errorf("expected Phase1, got %d", mgr.Current())
		}
	})

	t.Run("promote", func(t *testing.T) {
		mgr := phase.NewManager(model.Phase1)
		if err := mgr.Promote(); err != nil {
			t.Fatal(err)
		}
		if mgr.Current() != model.Phase2 {
			t.Errorf("expected Phase2 after promote, got %d", mgr.Current())
		}
	})

	t.Run("promote to specific phase", func(t *testing.T) {
		mgr := phase.NewManager(model.Phase1)
		if err := mgr.PromoteTo(model.Phase3); err != nil {
			t.Fatal(err)
		}
		if mgr.Current() != model.Phase3 {
			t.Errorf("expected Phase3, got %d", mgr.Current())
		}
	})

	t.Run("cannot demote", func(t *testing.T) {
		mgr := phase.NewManager(model.Phase3)
		err := mgr.PromoteTo(model.Phase1)
		if err == nil {
			t.Error("expected error for demotion")
		}
	})

	t.Run("cannot promote past phase 4", func(t *testing.T) {
		mgr := phase.NewManager(model.Phase4)
		err := mgr.Promote()
		if err == nil {
			t.Error("expected error for over-promotion")
		}
	})

	t.Run("phase gating", func(t *testing.T) {
		mgr := phase.NewManager(model.Phase2)
		if !mgr.IsAllowed(model.Phase1) {
			t.Error("Phase1 should be allowed at Phase2")
		}
		if !mgr.IsAllowed(model.Phase2) {
			t.Error("Phase2 should be allowed at Phase2")
		}
		if mgr.IsAllowed(model.Phase3) {
			t.Error("Phase3 should NOT be allowed at Phase2")
		}
	})

	t.Run("status output", func(t *testing.T) {
		mgr := phase.NewManager(model.Phase2)
		statuses := mgr.Status()
		if len(statuses) != 4 {
			t.Errorf("expected 4 phase statuses, got %d", len(statuses))
		}
		if statuses[0].Status != "completed" {
			t.Errorf("Phase1 should be completed, got %s", statuses[0].Status)
		}
		if statuses[1].Status != "active" {
			t.Errorf("Phase2 should be active, got %s", statuses[1].Status)
		}
		if statuses[2].Status != "locked" {
			t.Errorf("Phase3 should be locked, got %s", statuses[2].Status)
		}
	})
}

func TestCompilerEndToEnd(t *testing.T) {
	reg, catalog := setupTestRegistry(t)
	l := logger.New("[test]")

	t.Run("compile ipsec intent at phase1", func(t *testing.T) {
		compiler := intent.NewCompiler(reg, catalog, model.Phase1, l)
		yaml := []byte(`
kind: SecurityIntent
metadata:
  name: test-ipsec-e2e
spec:
  action: encrypt
  method: ipsec
  cipher: aes-gcm-256
`)
		device := model.DPUDevice{ID: "test-nvidia", Vendor: model.VendorNvidia}
		result, err := compiler.Compile(yaml, device)
		if err != nil {
			t.Fatal(err)
		}
		if result.Plan == nil {
			t.Fatal("expected a plan")
		}
		if len(result.Plan.Operations) != 1 {
			t.Errorf("expected 1 operation, got %d", len(result.Plan.Operations))
		}
	})

	t.Run("apply ipsec intent", func(t *testing.T) {
		compiler := intent.NewCompiler(reg, catalog, model.Phase1, l)
		yaml := []byte(`
kind: SecurityIntent
metadata:
  name: test-ipsec-apply
spec:
  action: encrypt
  method: ipsec
`)
		device := model.DPUDevice{ID: "test-intel", Vendor: model.VendorIntel}
		result, err := compiler.Apply(yaml, device)
		if err != nil {
			t.Fatal(err)
		}
		if len(result.Plan.Operations) != 1 {
			t.Errorf("expected 1 operation, got %d", len(result.Plan.Operations))
		}
	})

	t.Run("phase2 intent blocked at phase1", func(t *testing.T) {
		compiler := intent.NewCompiler(reg, catalog, model.Phase1, l)
		yaml := []byte(`
kind: NetworkingIntent
metadata:
  name: test-ovs-blocked
spec:
  action: offload-vswitch
  features:
    - ovs-datapath
`)
		device := model.DPUDevice{ID: "test-nvidia", Vendor: model.VendorNvidia}
		result, err := compiler.Compile(yaml, device)
		// Should return a result with warnings, not a fatal error
		if result == nil && err == nil {
			t.Fatal("expected either result or error")
		}
		if result != nil && result.Plan != nil && len(result.Plan.Warnings) == 0 {
			t.Error("expected warnings for phase2 features at phase1")
		}
	})

	t.Run("compile telemetry intent", func(t *testing.T) {
		compiler := intent.NewCompiler(reg, catalog, model.Phase1, l)
		yaml := []byte(`
kind: TelemetryIntent
metadata:
  name: test-sflow
spec:
  action: configure-sampling
  sampling:
    type: sflow
    rate: 1000
    collector_ip: 10.0.0.100
    collector_port: 6343
`)
		device := model.DPUDevice{ID: "test-broadcom", Vendor: model.VendorBroadcom}
		result, err := compiler.Compile(yaml, device)
		if err != nil {
			t.Fatal(err)
		}
		if len(result.Plan.Operations) != 1 {
			t.Errorf("expected 1 operation, got %d", len(result.Plan.Operations))
		}
		if result.Plan.Operations[0].Feature != model.FeatureSFlow {
			t.Errorf("expected sflow feature, got %s", result.Plan.Operations[0].Feature)
		}
	})

	t.Run("compile across all vendors", func(t *testing.T) {
		compiler := intent.NewCompiler(reg, catalog, model.Phase1, l)
		yaml := []byte(`
kind: SecurityIntent
metadata:
  name: cross-vendor-ipsec
spec:
  action: encrypt
  method: ipsec
`)
		for _, v := range model.AllVendors {
			device := model.DPUDevice{ID: "test-" + string(v), Vendor: v}
			result, err := compiler.Compile(yaml, device)
			if err != nil {
				t.Errorf("vendor %s: compile error: %v", v, err)
				continue
			}
			if len(result.Plan.Operations) != 1 {
				t.Errorf("vendor %s: expected 1 operation, got %d", v, len(result.Plan.Operations))
			}
		}
	})
}

func TestVendorBridges(t *testing.T) {
	l := logger.New("[test]")

	t.Run("intel discover", func(t *testing.T) {
		dev := model.DPUDevice{ID: "intel-test", Vendor: model.VendorIntel}
		b := intelBridge.New(dev, "", "", l)
		info, err := b.Discover()
		if err != nil {
			t.Fatal(err)
		}
		if info.ARMCores != 8 {
			t.Errorf("expected 8 ARM cores, got %d", info.ARMCores)
		}
		if info.MaxSpeed != "200G" {
			t.Errorf("expected 200G, got %s", info.MaxSpeed)
		}
	})

	t.Run("nvidia discover", func(t *testing.T) {
		dev := model.DPUDevice{ID: "nvidia-test", Vendor: model.VendorNvidia}
		b := nvidiaBridge.New(dev, "", l)
		info, err := b.Discover()
		if err != nil {
			t.Fatal(err)
		}
		if info.ARMCores != 16 {
			t.Errorf("expected 16 ARM cores, got %d", info.ARMCores)
		}
		if info.MaxSpeed != "400G" {
			t.Errorf("expected 400G, got %s", info.MaxSpeed)
		}
	})

	t.Run("intel macsec returns error", func(t *testing.T) {
		dev := model.DPUDevice{ID: "intel-test", Vendor: model.VendorIntel}
		b := intelBridge.New(dev, "", "", l)
		err := b.ConfigureMACsec(bridge.MACsecConfig{Enabled: true})
		if err == nil {
			t.Error("expected error for MACsec on Intel")
		}
	})

	t.Run("all bridges implement interface", func(t *testing.T) {
		dev := model.DPUDevice{ID: "test", Vendor: model.VendorIntel}
		var _ bridge.Bridge = intelBridge.New(dev, "", "", l)
		var _ bridge.Bridge = nvidiaBridge.New(model.DPUDevice{Vendor: model.VendorNvidia}, "", l)
		var _ bridge.Bridge = amdBridge.New(model.DPUDevice{Vendor: model.VendorAMD}, "", l)
		var _ bridge.Bridge = broadcomBridge.New(model.DPUDevice{Vendor: model.VendorBroadcom}, "", l)
	})
}
