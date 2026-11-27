package tunnel

import C "github.com/metacubex/mihomo/constant"

// ResolveRoute picks the adapter a connection for metadata would be handed
// to, by the same steps an incoming connection takes, without dialing it.
func ResolveRoute(metadata *C.Metadata) (C.Proxy, error) {
	fixMetadata(metadata)
	if err := preHandleMetadata(metadata); err != nil {
		return nil, err
	}
	proxy, _, err := resolveMetadata(metadata)
	return proxy, err
}
