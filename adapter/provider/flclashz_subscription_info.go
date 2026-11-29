package provider

import (
	"crypto/sha256"
	"fmt"

	"github.com/metacubex/http"
	"github.com/metacubex/mihomo/component/profile/cachefile"
	P "github.com/metacubex/mihomo/constant/provider"
)

// Never inherit a same-named provider's quota from another profile or URL.
// Hash the source identity instead of exposing subscription URLs in keys.
func subscriptionInfoCacheKey(profileID int64, name string, vehicle P.Vehicle) string {
	if profileID == 0 {
		return name
	}
	identity := vehicle.Url()
	if source, ok := vehicle.(interface{ ScopedCacheIdentity(int64) string }); ok {
		identity = source.ScopedCacheIdentity(profileID)
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d:%q:%q:%q", profileID, name, vehicle.Path(), identity)))
	return fmt.Sprintf("flclashz-provider:%x", sum)
}

func (pp *proxySetProvider) currentSubscriptionInfo() *SubscriptionInfo {
	pp.subscriptionMu.RLock()
	defer pp.subscriptionMu.RUnlock()
	return pp.subscriptionInfo
}

func (pp *proxySetProvider) readSubscriptionInfo(resp *http.Response) {
	value := resp.Header.Get("subscription-userinfo")
	if value == "" {
		return
	}
	pp.subscriptionMu.Lock()
	defer pp.subscriptionMu.Unlock()
	if pp.subscriptionClosed {
		return
	}
	cachefile.Cache().SetSubscriptionInfo(pp.subscriptionKey, value)
	pp.subscriptionInfo = NewSubscriptionInfo(value)
}
