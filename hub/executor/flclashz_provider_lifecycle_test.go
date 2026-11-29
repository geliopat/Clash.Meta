package executor

import (
	"testing"

	P "github.com/metacubex/mihomo/constant/provider"
)

type retiringProvider struct {
	name string
	closed int
}
func (p *retiringProvider) Name() string { return p.name }
func (p *retiringProvider) VehicleType() P.VehicleType { return P.HTTP }
func (p *retiringProvider) Type() P.ProviderType { return P.Rule }
func (p *retiringProvider) Initial() error { return nil }
func (p *retiringProvider) Update() error { return nil }
func (p *retiringProvider) Close() error { p.closed++; return nil }

func TestRetireScopedProvidersPreservesReusedInstances(t *testing.T) {
	reused := &retiringProvider{name: "keep"}
	old := &retiringProvider{name: "replace"}
	replacement := &retiringProvider{name: "replace"}
	deleted := &retiringProvider{name: "delete"}
	retireScopedProviders(map[string]*retiringProvider{
		"keep": reused, "replace": old, "delete": deleted,
	}, map[string]*retiringProvider{"keep": reused, "replace": replacement})
	if reused.closed != 0 || replacement.closed != 0 || old.closed != 1 || deleted.closed != 1 {
		t.Fatal("retirement did not follow native provider identity")
	}
}
