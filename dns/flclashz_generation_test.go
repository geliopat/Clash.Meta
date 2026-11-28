package dns

import (
	"context"
	"testing"
	"time"

	D "github.com/miekg/dns"
)

func TestNetworkGenerationRejectsInflightCacheWrite(t *testing.T) {
	client := &blockingClient{
		answeringClient: answeringClient{address: "udp://192.0.2.53:53", ip: "198.51.100.7"},
		entered: make(chan struct{}, 2),
		release: make(chan struct{}),
	}
	r := &Resolver{main: []dnsClient{client}, cache: Config{}.newCache()}
	query := new(D.Msg)
	query.SetQuestion("epoch.example.", D.TypeA)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	old := make(chan error, 1)
	go func() { _, err := r.ExchangeContext(ctx, query.Copy()); old <- err }()
	select {
	case <-client.entered:
	case <-ctx.Done(): t.Fatal("old query did not enter")
	}
	r.clearNetworkCache()
	newQuery := make(chan error, 1)
	go func() { _, err := r.ExchangeContext(ctx, query.Copy()); newQuery <- err }()
	select {
	case <-client.entered:
	case <-ctx.Done(): close(client.release); t.Fatal("new query joined old generation")
	}
	// Clear again while both exchanges are in flight.
	r.clearNetworkCache()
	close(client.release)
	for _, done := range []chan error{old, newQuery} {
		select {
		case err := <-done: if err != nil { t.Fatal(err) }
		case <-ctx.Done(): t.Fatal("query did not finish")
		}
	}
	if _, _, hit := getMsgFromCache(r.cache, query.Question[0]); hit {
		t.Fatal("pre-reset query repopulated cache")
	}
	if _, err := r.ExchangeContext(ctx, query.Copy()); err != nil { t.Fatal(err) }
	if _, _, hit := getMsgFromCache(r.cache, query.Question[0]); !hit {
		t.Fatal("current generation failed to cache answer")
	}
}

func TestNetworkGenerationResetAndCommit(t *testing.T) {
	var generation cacheGeneration
	old := generation.snapshot()
	value := 0
	generation.commit(old, func() { value = 1 })
	generation.reset(func() { value = 0 })
	generation.commit(old, func() { value = 2 })
	if value != 0 {
		t.Fatal("old generation wrote after reset")
	}
	current := generation.snapshot()
	if current != old+1 {
		t.Fatalf("generation = %d, want %d", current, old+1)
	}
	generation.commit(current, func() { value = 3 })
	if value != 3 {
		t.Fatal("current generation could not write")
	}
}
