package statistic

import "testing"

func TestFlClashZTrafficTotalsAndReset(t *testing.T) {
	m := &Manager{}
	m.PushUploaded(true, 10)
	m.PushDownloaded(true, 20)
	m.PushUploaded(false, 30)
	m.PushDownloaded(false, 40)
	if up, down := m.TotalTraffic(false); up != 40 || down != 60 {
		t.Fatalf("all traffic = %d/%d", up, down)
	}
	if up, down := m.TotalTraffic(true); up != 30 || down != 40 {
		t.Fatalf("proxy traffic = %d/%d", up, down)
	}
	m.ResetStatistic()
	for _, onlyProxy := range []bool{false, true} {
		if up, down := m.TotalTraffic(onlyProxy); up != 0 || down != 0 {
			t.Fatalf("after reset = %d/%d", up, down)
		}
	}
}
