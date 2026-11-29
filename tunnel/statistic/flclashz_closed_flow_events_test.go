package statistic

import "testing"

func TestClosedFlowEventsBoundedAndReplacement(t *testing.T) {
	m := &Manager{}
	s, err := m.SubscribeClosedFlows(1)
	if err != nil { t.Fatal(err) }
	s.publish(ClosedFlow{ID:"first"})
	s.publish(ClosedFlow{ID:"second"})
	if s.Dropped()!=1 { t.Fatal("expected one dropped event") }
	if event:=<-s.Events(); event.ID!="first" { t.Fatal("wrong event") }
	next,err:=m.SubscribeClosedFlows(2)
	if err!=nil { t.Fatal(err) }
	s.publish(ClosedFlow{ID:"old"})
	if _,ok:=<-s.Events(); ok { t.Fatal("old subscription still open") }
	next.publish(ClosedFlow{ID:"new"})
	if event:=<-next.Events();event.ID!="new" { t.Fatal("wrong new event") }
	_,_ = m.SubscribeClosedFlows(0)
	if _,ok:=<-next.Events();ok { t.Fatal("disabled subscription still open") }
}
