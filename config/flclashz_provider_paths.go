package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	P "github.com/metacubex/mihomo/constant/provider"
)

type scopedProviderPath struct {
	name string
	path string
	info os.FileInfo
	writable bool
}

// Resolve existing ancestors as well as the final file. A cache that does
// not exist yet can still be reached through a junction or directory alias.
func scopedProviderPathIdentity(path string) (string, os.FileInfo, error) {
	absolute, err := filepath.Abs(path)
	if err != nil { return "", nil, err }
	info, err := os.Stat(absolute)
	if err != nil && !os.IsNotExist(err) { return "", nil, err }
	if info != nil && !info.Mode().IsRegular() { return "", nil, fmt.Errorf("provider cache is not a regular file: %s", absolute) }
	current := absolute
	var missing []string
	for {
		resolved, err := filepath.EvalSymlinks(current)
		if err == nil {
			for i := len(missing)-1; i >= 0; i-- {
				resolved = filepath.Join(resolved, missing[i])
			}
			if runtime.GOOS == "windows" { resolved = strings.ToLower(resolved) }
			return filepath.Clean(resolved), info, nil
		}
		if !os.IsNotExist(err) { return "", nil, err }
		if _, statErr := os.Lstat(current); statErr == nil {
			return "", nil, fmt.Errorf("unresolved provider cache alias: %s", current)
		} else if !os.IsNotExist(statErr) {
			return "", nil, statErr
		}
		parent := filepath.Dir(current)
		if parent == current { return "", nil, err }
		missing = append(missing, filepath.Base(current))
		current = parent
	}
}

func validateScopedProviderPaths(proxies map[string]P.ProxyProvider, rules map[string]P.RuleProvider) error {
	var seen []scopedProviderPath
	check := func(p P.Provider) error {
		source, ok := p.(interface{ Vehicle() P.Vehicle })
		if !ok || p.VehicleType() == P.Inline || p.VehicleType() == P.Compatible { return nil }
		path := source.Vehicle().Path()
		key, info, err := scopedProviderPathIdentity(path)
		name := p.Type().String()+":"+p.Name()
		if err != nil { return fmt.Errorf("provider %s cache path: %w", name, err) }
		writable := p.VehicleType() == P.HTTP
		for _, other := range seen {
			if (writable || other.writable) && (key == other.path ||
				(info != nil && other.info != nil && os.SameFile(info, other.info))) {
				return fmt.Errorf("provider cache path conflict: %s and %s", other.name, name)
			}
		}
		seen = append(seen, scopedProviderPath{name: name, path: key, info: info, writable: writable})
		return nil
	}
	for _, p := range proxies { if err := check(p); err != nil { return err } }
	for _, p := range rules { if err := check(p); err != nil { return err } }
	return nil
}
