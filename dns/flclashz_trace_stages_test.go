package dns

import (
	"context"
	"testing"
)

func TestDNSStagesMainAndCache(t *testing.T) {
	records := recordQueries(t)
	r := newAnsweringResolver("udp://192.0.2.53:53")
	for i:=0;i<2;i++ {
		if _,err:=r.LookupIPv4(context.Background(),"stages.example");err!=nil { t.Fatal(err) }
	}
	got:=records()
	if len(got)!=2 || len(got[0].Stages)!=1 || got[0].Stages[0]!="main" ||
		len(got[1].Stages)!=1 || got[1].Stages[0]!="cache-hit" ||
		got[0].Upstream!=got[1].Upstream { t.Fatalf("unexpected diagnostics: %+v",got) }
}
