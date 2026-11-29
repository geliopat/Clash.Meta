package executor

import (
	"io"
	"reflect"

	P "github.com/metacubex/mihomo/constant/provider"
	"github.com/metacubex/mihomo/log"
)

// Only retired instances are closed. A reused native provider must keep
// its watcher and health-check state. Close happens before cache reuse.
func retireScopedProviders[T P.Provider](previous, next map[string]T) {
	for name, old := range previous {
		if replacement, ok := next[name]; ok {
			value := reflect.ValueOf(old)
			if value.IsValid() && value.Comparable() && any(old) == any(replacement) {
				continue
			}
		}
		if closer, ok := any(old).(io.Closer); ok {
			if err := closer.Close(); err != nil {
				log.Warnln("[Provider] retire %s: %v", name, err)
			}
		}
	}
}
