package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/metacubex/mihomo/component/resource"
	P "github.com/metacubex/mihomo/constant/provider"
)

type testPathProxy struct {
	P.ProxyProvider
	vehicle P.Vehicle
	name string
}
func (p *testPathProxy) Vehicle() P.Vehicle { return p.vehicle }
func (p *testPathProxy) VehicleType() P.VehicleType { return p.vehicle.Type() }
func (p *testPathProxy) Name() string { return p.name }
func (p *testPathProxy) Type() P.ProviderType { return P.Proxy }

type testPathRule struct {
	P.RuleProvider
	vehicle P.Vehicle
	name string
}
func (p *testPathRule) Vehicle() P.Vehicle { return p.vehicle }
func (p *testPathRule) VehicleType() P.VehicleType { return p.vehicle.Type() }
func (p *testPathRule) Name() string { return p.name }
func (p *testPathRule) Type() P.ProviderType { return P.Rule }

func TestScopedProviderPathConflict(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.yaml")
	proxy := &testPathProxy{vehicle: resource.NewHTTPVehicle("https://example.invalid/a", path, "", nil, resource.DefaultHttpTimeout, 0), name: "same"}
	rule := &testPathRule{vehicle: resource.NewFileVehicle(path), name: "same"}
	proxies := map[string]P.ProxyProvider{"same": proxy}
	rules := map[string]P.RuleProvider{"same": rule}
	if err := validateScopedProviderPaths(proxies, rules); err == nil {
		t.Fatal("shared writable cache accepted")
	}
	rule.vehicle = resource.NewFileVehicle(filepath.Join(filepath.Dir(path), "other.yaml"))
	if err := validateScopedProviderPaths(proxies, rules); err != nil { t.Fatal(err) }
	proxy.vehicle = resource.NewFileVehicle(rule.vehicle.Path())
	if err := validateScopedProviderPaths(proxies, rules); err != nil { t.Fatal("file-only sharing rejected", err) }
}

func TestScopedProviderPathIdentityResolvesMissingFileThroughAlias(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "real")
	if err := os.Mkdir(real, 0o755); err != nil { t.Fatal(err) }
	alias := filepath.Join(dir, "alias")
	if err := os.Symlink(real, alias); err != nil { t.Skip("symlink unavailable", err) }
	a, _, err := scopedProviderPathIdentity(filepath.Join(real, "future.yaml"))
	if err != nil { t.Fatal(err) }
	b, _, err := scopedProviderPathIdentity(filepath.Join(alias, "future.yaml"))
	if err != nil || a != b { t.Fatalf("alias identity: %q != %q: %v", a, b, err) }
}
