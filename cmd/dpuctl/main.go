package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/ravi/intent-compiler/internal/config"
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

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "discover":
		cmdDiscover(os.Args[2:])
	case "capabilities":
		cmdCapabilities(os.Args[2:])
	case "intent":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: dpuctl intent <plan|apply> -f <file> [--device <id>]")
			os.Exit(1)
		}
		cmdIntent(os.Args[2], os.Args[3:])
	case "phase":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: dpuctl phase <status|promote>")
			os.Exit(1)
		}
		cmdPhase(os.Args[2], os.Args[3:])
	case "features":
		cmdFeatures(os.Args[2:])
	case "status":
		cmdStatus(os.Args[2:])
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`dpuctl - DPU Intent Compiler CLI

Usage:
  dpuctl <command> [options]

Commands:
  discover       Discover DPU hardware on a host
  capabilities   Show capabilities of a specific DPU
  intent         Compile or apply an intent file
    plan         Dry-run: show what would be configured
    apply        Apply the intent to DPU hardware
  phase          Migration phase management
    status       Show current phase status
    promote      Advance to the next phase
  features       Show feature matrix
  status         Show offload status for a device

Options:
  --config <path>    Config file (default: config.yaml)
  --device <id>      Target device ID
  --vendor <name>    Filter by vendor (intel, nvidia, amd, broadcom)
  --host <name>      Filter by host
  --phase <n>        Filter by phase (1-4)
  -f <path>          Intent YAML file
  --dry-run          Show plan without applying

Examples:
  dpuctl discover --host host-42
  dpuctl capabilities --device bf3-host42
  dpuctl intent plan -f intent.yaml --device bf3-host42
  dpuctl intent apply -f intent.yaml --device ipu-host43
  dpuctl phase status
  dpuctl phase promote --to 2
  dpuctl features --vendor all --phase 1`)
}

// --- App initialization ---

type app struct {
	cfg      *config.Config
	registry *bridge.Registry
	catalog  *model.FeatureCatalog
	phaseMgr *phase.Manager
}

func initApp(args []string) *app {
	cfgPath := flagValue(args, "--config", "config.yaml")

	var cfg *config.Config
	if _, err := os.Stat(cfgPath); err == nil {
		var loadErr error
		cfg, loadErr = config.Load(cfgPath)
		if loadErr != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to load %s: %v, using defaults\n", cfgPath, loadErr)
			cfg = config.DefaultConfig()
		}
	} else {
		cfg = config.DefaultConfig()
	}

	l := logger.New("[dpuctl]")
	catalog := model.NewFeatureCatalog()
	phaseMgr := phase.NewManager(model.Phase(cfg.Phase.Current))
	registry := bridge.NewRegistry()

	// Register vendor bridges for all configured devices
	vendorsSeen := make(map[model.Vendor]bool)
	for _, dev := range cfg.Devices {
		if vendorsSeen[dev.Vendor] {
			continue
		}
		vendorsSeen[dev.Vendor] = true

		switch dev.Vendor {
		case model.VendorIntel:
			b := intelBridge.New(dev, dev.Address, cfg.Bridges.Intel.P4Program, l)
			_ = registry.Register(b)
		case model.VendorNvidia:
			b := nvidiaBridge.New(dev, dev.Address, l)
			_ = registry.Register(b)
		case model.VendorAMD:
			b := amdBridge.New(dev, cfg.Bridges.AMD.PSMEndpoint, l)
			_ = registry.Register(b)
		case model.VendorBroadcom:
			b := broadcomBridge.New(dev, cfg.Bridges.Broadcom.SONiCEndpoint, l)
			_ = registry.Register(b)
		}
	}

	// If no devices configured, register all bridges with placeholder devices for feature queries
	if len(cfg.Devices) == 0 {
		for _, v := range model.AllVendors {
			placeholder := model.DPUDevice{ID: "demo-" + string(v), Vendor: v, Host: "localhost"}
			switch v {
			case model.VendorIntel:
				_ = registry.Register(intelBridge.New(placeholder, "", "", l))
			case model.VendorNvidia:
				_ = registry.Register(nvidiaBridge.New(placeholder, "", l))
			case model.VendorAMD:
				_ = registry.Register(amdBridge.New(placeholder, "", l))
			case model.VendorBroadcom:
				_ = registry.Register(broadcomBridge.New(placeholder, "", l))
			}
		}
	}

	return &app{cfg: cfg, registry: registry, catalog: catalog, phaseMgr: phaseMgr}
}

// --- Commands ---

func cmdDiscover(args []string) {
	a := initApp(args)
	host := flagValue(args, "--host", "")
	vendor := flagValue(args, "--vendor", "")

	fmt.Println("DPU Device Discovery")
	fmt.Println("====================")

	for _, b := range a.registry.All() {
		if vendor != "" && string(b.Vendor()) != vendor {
			continue
		}
		info, err := b.Discover()
		if err != nil {
			fmt.Fprintf(os.Stderr, "  error discovering %s: %v\n", b.Vendor(), err)
			continue
		}
		if host != "" && info.Device.Host != host {
			continue
		}
		fmt.Printf("\nDevice: %s\n", info.Device.ID)
		fmt.Printf("  Vendor:       %s\n", info.Device.Vendor.DisplayName())
		fmt.Printf("  Model:        %s\n", info.Device.Model)
		fmt.Printf("  Host:         %s\n", info.Device.Host)
		fmt.Printf("  Address:      %s\n", info.Device.Address)
		fmt.Printf("  ARM Cores:    %d\n", info.ARMCores)
		fmt.Printf("  Max Speed:    %s\n", info.MaxSpeed)
		fmt.Printf("  PCIe Gen:     %d\n", info.PCIeGen)
		fmt.Printf("  Capabilities: %d features\n", len(info.Capabilities))
	}
}

func cmdCapabilities(args []string) {
	a := initApp(args)
	vendorStr := flagValue(args, "--vendor", "")
	deviceID := flagValue(args, "--device", "")

	if vendorStr == "" && deviceID == "" {
		// Show all vendors
		for _, v := range model.AllVendors {
			printVendorCapabilities(a, v)
		}
		return
	}

	if deviceID != "" {
		dev, err := a.cfg.FindDevice(deviceID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		printVendorCapabilities(a, dev.Vendor)
		return
	}

	v, err := model.ParseVendor(vendorStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	printVendorCapabilities(a, v)
}

func printVendorCapabilities(a *app, v model.Vendor) {
	b, err := a.registry.Get(v)
	if err != nil {
		fmt.Fprintf(os.Stderr, "no bridge for %s\n", v)
		return
	}

	caps := b.Capabilities()
	fmt.Printf("\n%s Capabilities (%d features)\n", v.DisplayName(), len(caps))
	fmt.Printf("SDK: %s\n", v.SDKName())
	fmt.Println(strings.Repeat("-", 50))

	for _, p := range model.AllPhases {
		info := model.GetPhaseInfo(p)
		fmt.Printf("\n  Phase %d: %s (%s risk)\n", p, info.Name, info.Risk)
		for _, fid := range caps {
			spec, ok := a.catalog.Features[fid]
			if !ok || spec.Phase != p {
				continue
			}
			impl := spec.VendorImpl[v]
			fmt.Printf("    [%s] %s", fid, spec.Name)
			if impl.Method != "" {
				fmt.Printf(" — %s", impl.Method)
			}
			if impl.Notes != "" {
				fmt.Printf(" (%s)", impl.Notes)
			}
			fmt.Println()
		}
	}
}

func cmdIntent(subcommand string, args []string) {
	a := initApp(args)
	filePath := flagValue(args, "-f", "")
	deviceID := flagValue(args, "--device", "")

	if filePath == "" {
		fmt.Fprintln(os.Stderr, "error: -f <intent-file> is required")
		os.Exit(1)
	}

	intentData, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading %s: %v\n", filePath, err)
		os.Exit(1)
	}

	// Find target device
	var device model.DPUDevice
	if deviceID != "" {
		dev, err := a.cfg.FindDevice(deviceID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		device = *dev
	} else {
		// Use first configured device or create a demo device
		if len(a.cfg.Devices) > 0 {
			device = a.cfg.Devices[0]
		} else {
			device = model.DPUDevice{
				ID: "demo-nvidia", Vendor: model.VendorNvidia,
				Host: "localhost", Model: "bluefield-3",
			}
		}
	}

	l := logger.New("[compiler]")
	compiler := intent.NewCompiler(a.registry, a.catalog, a.phaseMgr.Current(), l)

	switch subcommand {
	case "plan":
		result, err := compiler.Compile(intentData, device)
		if err != nil {
			fmt.Fprintf(os.Stderr, "compilation error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("\n--- DRY RUN ---")
		fmt.Println(intent.PlanSummary(result.Plan))
		if result.Error != nil {
			fmt.Fprintf(os.Stderr, "\nplan has errors: %v\n", result.Error)
			os.Exit(1)
		}

	case "apply":
		dryRun := hasFlag(args, "--dry-run")
		if dryRun {
			result, err := compiler.Compile(intentData, device)
			if err != nil {
				fmt.Fprintf(os.Stderr, "compilation error: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("\n--- DRY RUN ---")
			fmt.Println(intent.PlanSummary(result.Plan))
			return
		}

		result, err := compiler.Apply(intentData, device)
		if err != nil {
			fmt.Fprintf(os.Stderr, "apply error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("\n--- APPLIED ---")
		fmt.Println(intent.PlanSummary(result.Plan))

	default:
		fmt.Fprintf(os.Stderr, "unknown intent subcommand: %s\n", subcommand)
		os.Exit(1)
	}
}

func cmdPhase(subcommand string, args []string) {
	a := initApp(args)

	switch subcommand {
	case "status":
		statuses := a.phaseMgr.Status()
		fmt.Println(phase.FormatStatus(statuses))

	case "promote":
		toStr := flagValue(args, "--to", "")
		if toStr != "" {
			to, err := strconv.Atoi(toStr)
			if err != nil {
				fmt.Fprintf(os.Stderr, "invalid phase number: %s\n", toStr)
				os.Exit(1)
			}
			if err := a.phaseMgr.PromoteTo(model.Phase(to)); err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Promoted to Phase %d: %s\n", to, model.GetPhaseInfo(model.Phase(to)).Name)
		} else {
			if err := a.phaseMgr.Promote(); err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
				os.Exit(1)
			}
			curr := a.phaseMgr.Current()
			fmt.Printf("Promoted to Phase %d: %s\n", curr, model.GetPhaseInfo(curr).Name)
		}

	default:
		fmt.Fprintf(os.Stderr, "unknown phase subcommand: %s\n", subcommand)
		os.Exit(1)
	}
}

func cmdFeatures(args []string) {
	a := initApp(args)
	vendorStr := flagValue(args, "--vendor", "all")
	phaseStr := flagValue(args, "--phase", "")

	fmt.Println("DPU Feature Matrix")
	fmt.Println("==================")

	var vendors []model.Vendor
	if vendorStr == "all" {
		vendors = model.AllVendors
	} else {
		v, err := model.ParseVendor(vendorStr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		vendors = []model.Vendor{v}
	}

	var phases []model.Phase
	if phaseStr != "" {
		p, err := strconv.Atoi(phaseStr)
		if err != nil || p < 1 || p > 4 {
			fmt.Fprintf(os.Stderr, "error: invalid phase %q\n", phaseStr)
			os.Exit(1)
		}
		phases = []model.Phase{model.Phase(p)}
	} else {
		phases = model.AllPhases
	}

	// Print header
	fmt.Printf("\n%-35s %-8s", "Feature", "Phase")
	for _, v := range vendors {
		fmt.Printf(" %-15s", v.DisplayName())
	}
	fmt.Println()
	fmt.Println(strings.Repeat("-", 35+8+15*len(vendors)))

	for _, p := range phases {
		info := model.GetPhaseInfo(p)
		fmt.Printf("\n--- Phase %d: %s (%s) ---\n", p, info.Name, info.Risk)

		features := a.catalog.GetByPhase(p)
		for _, f := range features {
			fmt.Printf("%-35s %-8d", f.Name, f.Phase)
			for _, v := range vendors {
				impl, ok := f.VendorImpl[v]
				if !ok || !impl.Supported {
					fmt.Printf(" %-15s", "--")
				} else if impl.Method != "" {
					display := impl.Method
					if len(display) > 13 {
						display = display[:13]
					}
					fmt.Printf(" %-15s", display)
				} else {
					fmt.Printf(" %-15s", "Yes")
				}
			}
			fmt.Println()
		}
	}
}

func cmdStatus(args []string) {
	a := initApp(args)
	deviceID := flagValue(args, "--device", "")

	if deviceID != "" {
		dev, err := a.cfg.FindDevice(deviceID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		b, err := a.registry.Get(dev.Vendor)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		status, err := b.Status()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error querying status: %v\n", err)
			os.Exit(1)
		}
		printDeviceStatus(status)
		return
	}

	// Show all devices
	for _, b := range a.registry.All() {
		status, err := b.Status()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error querying %s: %v\n", b.Vendor(), err)
			continue
		}
		printDeviceStatus(status)
	}
}

func printDeviceStatus(s *model.DeviceStatus) {
	health := "HEALTHY"
	if !s.Healthy {
		health = "UNHEALTHY"
	}
	online := "ONLINE"
	if !s.Online {
		online = "OFFLINE"
	}
	fmt.Printf("\nDevice: %s [%s] [%s]\n", s.DeviceID, online, health)
	if s.Error != "" {
		fmt.Printf("  Error: %s\n", s.Error)
	}
	for _, o := range s.Offloads {
		active := "active"
		if !o.Active {
			active = "inactive"
		}
		fmt.Printf("  %s: %s\n", o.Feature, active)
	}
}

// --- Flag parsing helpers ---

func flagValue(args []string, flag, defaultVal string) string {
	for i, a := range args {
		if a == flag && i+1 < len(args) {
			return args[i+1]
		}
	}
	return defaultVal
}

func hasFlag(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
}
