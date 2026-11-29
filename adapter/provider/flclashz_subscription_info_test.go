package provider

import (
	"testing"
	"time"

	"github.com/metacubex/http"
	"github.com/metacubex/mihomo/component/resource"
)

func TestSubscriptionInfoCacheIdentitySeparatesProfilesAndSources(t *testing.T) {
	first := resource.NewHTTPVehicle("https://a.invalid/list", "cache.yaml", "", nil, time.Second, 0)
	changedURL := resource.NewHTTPVehicle("https://b.invalid/list", "cache.yaml", "", nil, time.Second, 0)
	changedPath := resource.NewHTTPVehicle("https://a.invalid/list", "other.yaml", "", nil, time.Second, 0)
	key := subscriptionInfoCacheKey(1, "same", first)
	if key == "" || key != subscriptionInfoCacheKey(1, "same", first) ||
		key == subscriptionInfoCacheKey(2, "same", first) ||
		key == subscriptionInfoCacheKey(1, "same", changedURL) ||
		key == subscriptionInfoCacheKey(1, "same", changedPath) ||
		key == subscriptionInfoCacheKey(1, "other", first) {
		t.Fatal("metadata cache identity collision")
	}
	if subscriptionInfoCacheKey(0, "same", first) != "same" {
		t.Fatal("legacy metadata lookup changed")
	}
}

func TestRetiredProviderIgnoresLateSubscriptionHeader(t *testing.T) {
	p := &proxySetProvider{subscriptionClosed: true}
	resp := &http.Response{Header: http.Header{"Subscription-Userinfo": []string{"upload=10; download=20; total=30"}}}
	p.readSubscriptionInfo(resp)
	if p.currentSubscriptionInfo() != nil {
		t.Fatal("retired provider accepted subscription metadata")
	}
}

func TestScopedSubscriptionCacheSeparatesCredentials(t *testing.T) {
	a := resource.NewHTTPVehicle("https://example.invalid/list", "cache", "", http.Header{"Authorization": {"a"}}, time.Second, 0)
	b := resource.NewHTTPVehicle("https://example.invalid/list", "cache", "", http.Header{"Authorization": {"b"}}, time.Second, 0)
	if subscriptionInfoCacheKey(1, "same", a) == subscriptionInfoCacheKey(1, "same", b) {
		t.Fatal("different authenticated sources share quota metadata")
	}
}
