package resource

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/metacubex/mihomo/common/utils"
	P "github.com/metacubex/mihomo/constant/provider"
)

type observedWaitContext struct {
	context.Context
	waiting chan struct{}
	once sync.Once
}

func (c *observedWaitContext) Done() <-chan struct{} {
	c.once.Do(func() { close(c.waiting) })
	return c.Context.Done()
}

func TestScopedFetcherRefreshSharesResultAndError(t *testing.T) {
	for _, expected := range []error{nil, errors.New("fetch failed")} {
		var refresh scopedFetcherRefresh[string]
		entered, release := make(chan struct{}), make(chan struct{})
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		waiter := &observedWaitContext{Context: ctx, waiting: make(chan struct{})}
		type result struct {
			value string
			same bool
			err error
		}
		first, second := make(chan result, 1), make(chan result, 1)
		go func() {
			v, same, err := refresh.run(ctx, func() (string, bool, error) {
				close(entered)
				<-release
				return "data", true, expected
			})
			first <- result{v, same, err}
		}()
		<-entered
		go func() {
			v, same, err := refresh.run(waiter, func() (string, bool, error) {
				return "", false, errors.New("duplicate fetch")
			})
			second <- result{v, same, err}
		}()
		select {
		case <-waiter.waiting:
		case <-time.After(2*time.Second):
			close(release)
			t.Fatal("second caller did not join")
		}
		close(release)
		for _, ch := range []chan result{first, second} {
			select {
			case got := <-ch:
				if got.value != "data" || !got.same || got.err != expected {
					t.Fatalf("unexpected shared result: %+v", got)
				}
			case <-time.After(2*time.Second):
				t.Fatal("refresh did not settle")
			}
		}
		v, _, err := refresh.run(ctx, func() (string, bool, error) { return "later", false, nil })
		if v != "later" || err != nil {
			t.Fatal("later independent check was suppressed")
		}
	}
}

type canceledFetcherVehicle struct {
	path string
	started chan struct{}
	release chan struct{}
	writes int
}

func (v *canceledFetcherVehicle) Path() string { return v.path }
func (v *canceledFetcherVehicle) Url() string { return "https://example.invalid/provider" }
func (v *canceledFetcherVehicle) Proxy() string { return "" }
func (v *canceledFetcherVehicle) Type() P.VehicleType { return P.HTTP }
func (v *canceledFetcherVehicle) Read(context.Context, utils.HashType) ([]byte, utils.HashType, error) {
	close(v.started)
	<-v.release // Simulate a transport delivering a late response despite cancel.
	data := []byte("new")
	return data, utils.MakeHash(data), nil
}
func (v *canceledFetcherVehicle) Write([]byte) error { v.writes++; return nil }

func TestRetiredFetcherCannotInstallLateResponse(t *testing.T) {
	v := &canceledFetcherVehicle{path: filepath.Join(t.TempDir(), "provider.yaml"),
		started: make(chan struct{}), release: make(chan struct{})}
	f := NewFetcher("retired", time.Hour, v, nil, func(data []byte) (string, error) {
		return string(data), nil
	}, nil)
	done := make(chan error, 1)
	go func() { _, _, err := f.fetchRemote(); done <- err }()
	<-v.started
	if err := f.Close(); err != nil { t.Fatal(err) }
	close(v.release)
	if err := <-done; !errors.Is(err, context.Canceled) || v.writes != 0 {
		t.Fatalf("retired provider update: %v, writes=%d", err, v.writes)
	}
}

func TestScopedHTTPVehicleWriteReplacesAndCleansStaging(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "provider.yaml")
	if err := os.WriteFile(path, []byte("old longer cache"), 0o600); err != nil { t.Fatal(err) }
	if err := writeScopedHTTPVehicle(path, []byte("new")); err != nil { t.Fatal(err) }
	if data, err := os.ReadFile(path); err != nil || string(data) != "new" {
		t.Fatalf("cache = %q, %v", data, err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Fatalf("staging residue = %v, %v", entries, err)
	}
}

func TestInitialRemoteCheckCreditIsSingleUseAndCanceled(t *testing.T) {
	v := &canceledFetcherVehicle{path: filepath.Join(t.TempDir(), "provider.yaml")}
	f := NewFetcher("initial", time.Hour, v, nil, func(data []byte) (string, error) {
		return string(data), nil
	}, nil)
	if f.ConsumeInitialRemoteCheck() {
		t.Fatal("cached initialization granted remote credit")
	}
	f.initialRemoteChecked.Store(true)
	if !f.ConsumeInitialRemoteCheck() || f.ConsumeInitialRemoteCheck() {
		t.Fatal("remote credit must be consumed only once")
	}
	f.initialRemoteChecked.Store(true)
	if err := f.Close(); err != nil { t.Fatal(err) }
	if f.ConsumeInitialRemoteCheck() {
		t.Fatal("retired fetcher granted remote credit")
	}
}
