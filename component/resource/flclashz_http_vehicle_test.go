package resource

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/metacubex/http"
	"github.com/metacubex/mihomo/common/utils"
	"github.com/metacubex/mihomo/component/profile/cachefile"
)

type testVehicleETagCache map[string]cachefile.EtagWithHash

func (c testVehicleETagCache) GetETagWithHash(url string) cachefile.EtagWithHash {
	return c[url]
}

func (c testVehicleETagCache) SetETagWithHash(url string, value cachefile.EtagWithHash) {
	c[url] = value
}

func TestBoundedHTTPVehicleConditionalRequest(t *testing.T) {
	const url = "https://example.invalid/geo"
	v := NewHTTPVehicle(url, "unused", "", http.Header{"X-Original": {"keep"}}, time.Second, 16)
	old := utils.MakeHash([]byte("old"))
	c := testVehicleETagCache{url: {Hash: old, ETag: "\"v1\""}}
	cache := func() httpVehicleETagCache { return c }
	request := func(_ context.Context, actual string, h http.Header) (*http.Response, error) {
		if actual != url || h.Get("If-None-Match") != "\"v1\"" || h.Get("X-Original") != "keep" {
			t.Fatalf("unexpected conditional request: %s %v", actual, h)
		}
		return &http.Response{StatusCode: http.StatusNotModified, Body: io.NopCloser(strings.NewReader(""))}, nil
	}
	data, hash, err := v.read(context.Background(), old, request, true, cache)
	if err != nil || data != nil || !hash.Equal(old) {
		t.Fatalf("304 = %q %v %v", data, hash, err)
	}
	if v.header.Get("If-None-Match") != "" {
		t.Fatal("conditional request mutated original headers")
	}
}

func TestBoundedHTTPVehicleChecksHashBeforeSendingETag(t *testing.T) {
	const url = "https://example.invalid/geo"
	v := NewHTTPVehicle(url, "unused", "", nil, time.Second, 16)
	c := testVehicleETagCache{url: {Hash: utils.MakeHash([]byte("other")), ETag: "\"v1\""}}
	request := func(_ context.Context, _ string, h http.Header) (*http.Response, error) {
		if h.Get("If-None-Match") != "" {
			t.Fatal("validator for another file was sent")
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Etag": {"\"v2\""}}, Body: io.NopCloser(strings.NewReader("new")), ContentLength: 3}, nil
	}
	data, hash, err := v.read(context.Background(), utils.MakeHash([]byte("old")), request, true, func() httpVehicleETagCache { return c })
	if err != nil || string(data) != "new" || !hash.Equal(utils.MakeHash(data)) {
		t.Fatalf("read = %q %v %v", data, hash, err)
	}
	if entry := c[url]; !entry.Hash.Equal(hash) || entry.ETag != "\"v2\"" {
		t.Fatalf("validator was not updated: %+v", entry)
	}
}

func TestBoundedHTTPVehicleRejectsOversizedBody(t *testing.T) {
	const url = "https://example.invalid/geo"
	v := NewHTTPVehicle(url, "unused", "", nil, time.Second, 4)
	for _, length := range []int64{5, -1} {
		c := testVehicleETagCache{}
		request := func(context.Context, string, http.Header) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusOK, ContentLength: length, Body: io.NopCloser(strings.NewReader("12345"))}, nil
		}
		data, _, err := v.read(context.Background(), utils.HashType{}, request, true, func() httpVehicleETagCache { return c })
		if data != nil || !errors.Is(err, ErrHTTPVehicleTooLarge) || len(c) != 0 {
			t.Fatalf("oversized response accepted: %q %v %v", data, err, c)
		}
	}
}

func TestBoundedHTTPVehicleAcceptsExactLimit(t *testing.T) {
	v := NewHTTPVehicle("https://example.invalid/geo", "unused", "", nil, time.Second, 4)
	request := func(context.Context, string, http.Header) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, ContentLength: -1, Body: io.NopCloser(strings.NewReader("1234"))}, nil
	}
	data, hash, err := v.read(context.Background(), utils.HashType{}, request, true, func() httpVehicleETagCache { return nil })
	if err != nil || string(data) != "1234" || !hash.Equal(utils.MakeHash(data)) {
		t.Fatalf("exact limit = %q %v %v", data, hash, err)
	}
}

func TestBoundedHTTPVehicleRejectsInvalidLimit(t *testing.T) {
	v := NewHTTPVehicle("https://example.invalid/geo", "unused", "", nil, time.Second, 0)
	_, _, err := v.ReadWithRequest(context.Background(), utils.HashType{}, func(context.Context, string, http.Header) (*http.Response, error) {
		t.Fatal("invalid limit reached request")
		return nil, nil
	})
	if err == nil {
		t.Fatal("unbounded host request was allowed")
	}
}

func TestProviderDeferredValidatorOnlyPublishedAfterAcceptance(t *testing.T) {
	const url = "https://example.invalid/provider"
	v := NewHTTPVehicle(url, "unused", "", nil, time.Second, 16)
	old := utils.MakeHash([]byte("old"))
	c := testVehicleETagCache{url: {Hash: old, ETag: "old"}}
	request := func(context.Context, string, http.Header) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Etag": {"new"}},
			Body: io.NopCloser(strings.NewReader("new")), ContentLength: 3}, nil
	}
	var accept func()
	_, hash, err := v.readDeferred(context.Background(), old, request, true, func() httpVehicleETagCache { return c }, &accept)
	if err != nil || accept == nil { t.Fatalf("read: %v", err) }
	if c[url].ETag != "old" { t.Fatal("unaccepted response changed validator") }
	accept()
	if c[url].ETag != "new" || !c[url].Hash.Equal(hash) {
		t.Fatal("accepted response did not publish validator")
	}
}

func TestDeferredProviderReadRejectsPartialOrTruncatedResponse(t *testing.T) {
	v := NewHTTPVehicle("https://example.invalid/provider", "unused", "", nil, time.Second, 16)
	for _, status := range []int{http.StatusPartialContent, http.StatusOK} {
		var accept func()
		_, _, err := v.readDeferred(context.Background(), utils.HashType{}, func(context.Context, string, http.Header) (*http.Response, error) {
			return &http.Response{StatusCode: status, Status: "incomplete", Body: io.NopCloser(strings.NewReader("abc")), ContentLength: 4}, nil
		}, true, func() httpVehicleETagCache { return nil }, &accept)
		if err == nil || accept != nil {
			t.Fatal("incomplete provider response eligible for acceptance")
		}
	}
}

func TestScopedHTTPIdentitySeparatesRequestHeaders(t *testing.T) {
	const url = "https://example.invalid/provider"
	a := NewHTTPVehicle(url, "cache.yaml", "", http.Header{"Authorization": {"a"}}, time.Second, 0)
	b := NewHTTPVehicle(url, "cache.yaml", "", http.Header{"Authorization": {"b"}}, time.Second, 0)
	if a.ScopedCacheIdentity(1) == b.ScopedCacheIdentity(1) ||
		a.ScopedCacheIdentity(1) == a.ScopedCacheIdentity(2) {
		t.Fatal("different scoped HTTP sources share validators")
	}
	c := testVehicleETagCache{}
	scopedHTTPETagCache{c, a.ScopedCacheIdentity(1)}.SetETagWithHash(url, cachefile.EtagWithHash{ETag: "first"})
	if got := (scopedHTTPETagCache{c, b.ScopedCacheIdentity(1)}).GetETagWithHash(url); got.ETag != "" {
		t.Fatal("foreign validator returned")
	}
}
