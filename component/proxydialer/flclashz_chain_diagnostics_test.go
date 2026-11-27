package proxydialer

import (
	"errors"
	"sync"
	"testing"
)

func TestChainDiagnosticsBoundedAndGenerationSafe(t *testing.T) {
	EnableChainDiagnostics(false)
	if beginChainObservation("group","target","tcp") != nil { t.Fatal("enabled by default") }
	EnableChainDiagnostics(true)
	defer EnableChainDiagnostics(false)
	old := beginChainObservation("old","target","tcp")
	EnableChainDiagnostics(true)
	old(nil, errors.New("failure"))
	if len(ChainDiagnosticsSnapshot()) != 0 { t.Fatal("old generation leaked") }
	var wg sync.WaitGroup
	for i:=0;i<300;i++ {
		wg.Add(1)
		go func(){ defer wg.Done(); beginChainObservation("group","target","tcp")(nil,errors.New("failure")) }()
	}
	wg.Wait()
	got:=ChainDiagnosticsSnapshot()
	if len(got)!=256 || got[0].DialSucceeded || got[0].Group!="group" { t.Fatalf("unexpected observations: %d",len(got)) }
}
