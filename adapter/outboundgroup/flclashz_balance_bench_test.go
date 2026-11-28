package outboundgroup

import (
	"fmt"
	"testing"
	"time"

	C "github.com/metacubex/mihomo/constant"
)

type benchmarkAdaptiveProxy struct {
	C.Proxy
	history []C.DelayHistory
}

func (p *benchmarkAdaptiveProxy) AliveForTestUrl(string)bool{return true}
func (p *benchmarkAdaptiveProxy) DelayHistoryForTestUrl(string)[]C.DelayHistory{return append([]C.DelayHistory(nil),p.history...)}

func BenchmarkFlClashZBalanceSelection(b *testing.B){
	for _,n:=range []int{8,32,128}{
		proxies:=make([]C.Proxy,n)
		now:=time.Now()
		for i:=range proxies{
			p:=&benchmarkAdaptiveProxy{}
			for j:=0;j<10;j++{p.history=append(p.history,C.DelayHistory{Time:now,Delay:uint16(30+i+j%3)})}
			proxies[i]=p
		}
		for _,strategy:=range []struct{name string;make func(string)strategyFn}{
			{"round-robin",strategyRoundRobin},{"adaptive-balance",strategyAdaptiveBalance},
		}{
			b.Run(fmt.Sprintf("%s/%d",strategy.name,n),func(b *testing.B){
				selectMember:=strategy.make(testUrl)
				b.ReportAllocs()
				b.ResetTimer()
				for i:=0;i<b.N;i++{_ = selectMember(proxies,nil,true)}
			})
		}
	}
}
