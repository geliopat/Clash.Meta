package outboundgroup

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	C "github.com/metacubex/mihomo/constant"
	P "github.com/metacubex/mihomo/constant/provider"

	"github.com/stretchr/testify/require"
)

func TestURLTestLeavesAnUnmeasuredPickOnceAMemberIsMeasured(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	first, measured := namedProxy("first"), namedProxy("measured")
	group, err := NewURLTest(
		GroupCommonOption{Name: "auto", URL: server.URL},
		URLTestOption{},
		namedProxy("COMPATIBLE"),
		[]P.ProxyProvider{&fakeProvider{name: "p", proxies: []C.Proxy{first, measured}}},
	)
	require.NoError(t, err)
	require.Equal(t, "first", group.Now())

	_, err = measured.URLTest(context.Background(), server.URL, nil)
	require.NoError(t, err)

	require.Equal(t, "first", group.Now())

	time.Sleep(unmeasuredPickHold)
	require.Equal(t, "measured", group.Now())
}

type replacementURLTestProvider struct {
	fakeProvider
	version uint32
}

func (p *replacementURLTestProvider) Version() uint32 { return p.version }

func TestURLTestImmediatelyDropsReplacedProviderInstance(t *testing.T) {
	old, replacement := namedProxy("same"), namedProxy("same")
	fallback := namedProxy("COMPATIBLE")
	provider := &replacementURLTestProvider{fakeProvider: fakeProvider{name: "p", proxies: []C.Proxy{old}}, version: 1}
	group, err := NewURLTest(GroupCommonOption{Name: "auto", URL: testUrl}, URLTestOption{}, fallback, []P.ProxyProvider{provider})
	require.NoError(t, err)
	require.Same(t, old, group.fast(false))
	provider.proxies = []C.Proxy{replacement}
	provider.version++
	require.Same(t, replacement, group.fast(false))
	group.ForceSet("same")
	require.Same(t, replacement, group.fast(false))
	provider.proxies = nil
	provider.version++
	require.Same(t, fallback, group.fast(false))
	require.Nil(t, group.providerProxies)
}

func TestSelectorConcurrentReadAndManualSelection(t *testing.T) {
	a, b := namedProxy("A"), namedProxy("B")
	group, err := NewSelector(GroupCommonOption{Name: "select", URL: testUrl}, SelectorOption{}, a,
		[]P.ProxyProvider{&fakeProvider{name: "p", proxies: []C.Proxy{a, b}}})
	require.NoError(t, err)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			group.ForceSet("A")
			group.ForceSet("B")
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			_ = group.Now()
		}
	}()
	wg.Wait()
	require.Equal(t, "B", group.Now())
}

type blockingGroupHealthProvider struct {
	fakeProvider
	entered chan struct{}
	release chan struct{}
}

func (p *blockingGroupHealthProvider) HealthCheck() {
	p.entered <- struct{}{}
	<-p.release
}

func TestGroupHealthCheckHasSingleOwner(t *testing.T) {
	p := &blockingGroupHealthProvider{entered: make(chan struct{}, 2), release: make(chan struct{})}
	group := NewGroupBase(GroupBaseOption{Name: "test", Providers: []P.ProxyProvider{p}})
	done := make(chan struct{})
	go func() {
		defer close(done)
		group.healthCheck()
	}()
	defer func() {
		close(p.release)
		<-done
	}()
	select {
	case <-p.entered:
	case <-time.After(3*time.Second):
		t.Fatal("health check did not start")
	}
	second := make(chan struct{})
	go func() {
		group.healthCheck()
		close(second)
	}()
	select {
	case <-second:
	case <-p.entered:
		t.Fatal("second health check overlapped first")
	case <-time.After(3*time.Second):
		t.Fatal("second health check did not return")
	}
	group.onDialSuccess()
}
