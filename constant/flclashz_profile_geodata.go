package constant

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// GeoDataKind identifies a native geodata resource independently of its
// filename and of the active IP database format.
type GeoDataKind uint8

const (
	GeoDataIP GeoDataKind = iota
	GeoDataSite
	GeoDataMMDB
	GeoDataASN
	geoDataKindCount
)

// ProfileGeoSources contains the effective, already resolved URLs. The host
// must resolve subscription/default/override precedence before initializing
// a new process. Changing a source requires a new process, not a live switch.
type ProfileGeoSources struct {
	GeoIP   string
	GeoSite string
	MMDB    string
	ASN     string
}

type profileGeoData struct {
	id    int64
	paths [geoDataKindCount]string
}

var geoDataNames = [geoDataKindCount]string{
	"GeoIP.dat", "GeoSite.dat", "geoip.metadb", "ASN.mmdb",
}

var geoDataFolders = [geoDataKindCount]string{
	"geoip", "geosite", "mmdb", "asn",
}

func geoDataKindForName(name string) (GeoDataKind, bool) {
	switch strings.ToLower(name) {
	case "geoip.dat":
		return GeoDataIP, true
	case "geosite.dat":
		return GeoDataSite, true
	case "geoip.metadb", "geoip.db", "country.mmdb":
		return GeoDataMMDB, true
	case "asn.mmdb":
		return GeoDataASN, true
	default:
		return 0, false
	}
}

// ConfigureProfileGeoData establishes one immutable scope for this process.
// Call after SetHomeDir and before any config parsing, matcher construction,
// MMDB/ASN reader initialization or geo update. It deliberately cannot switch
// a running process: Mihomo's native matcher caches and mapped databases are
// process-global. No changes are made to the legacy shared paths.
func ConfigureProfileGeoData(id int64, sources ProfileGeoSources) error {
	return Path.configureProfileGeoData(id, sources)
}

func (p *path) configureProfileGeoData(id int64, sources ProfileGeoSources) error {
	if id <= 0 {
		return fmt.Errorf("invalid geodata profile id")
	}
	if p.homeDir == "" {
		return fmt.Errorf("geodata home directory is unset")
	}
	home, err := filepath.Abs(p.homeDir)
	if err != nil {
		return err
	}
	urls := [geoDataKindCount]string{sources.GeoIP, sources.GeoSite, sources.MMDB, sources.ASN}
	candidate := &profileGeoData{id: id}
	for kind, url := range urls {
		if strings.TrimSpace(url) == "" {
			return fmt.Errorf("missing effective geodata source for %s", geoDataFolders[kind])
		}
		sum := sha256.Sum256([]byte(url))
		candidate.paths[kind] = filepath.Join(home, "profiles", "geodata",
			strconv.FormatInt(id, 10), geoDataFolders[kind], hex.EncodeToString(sum[:]), geoDataNames[kind])
	}

	p.geoProfileMu.Lock()
	defer p.geoProfileMu.Unlock()
	if previous := p.geoProfile.Load(); previous != nil {
		if *previous == *candidate {
			return nil
		}
		return fmt.Errorf("geodata profile or source changed; a new core process is required")
	}
	for _, file := range candidate.paths {
		if err := makeGeoDataDirectory(home, filepath.Dir(file)); err != nil {
			return err
		}
		for _, name := range []string{file, file + ".pending"} {
			info, err := os.Lstat(name)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return err
			}
			if !info.Mode().IsRegular() {
				return fmt.Errorf("invalid profile geodata file: %s", name)
			}
		}
	}
	p.geoProfile.Store(candidate)
	return nil
}

// Refuse directory symlinks instead of silently sharing another profile's
// resources. This checks existing path components at setup; the host still
// owns the user-data directory and must not run with an untrusted data root.
func makeGeoDataDirectory(home, directory string) error {
	rel, err := filepath.Rel(home, directory)
	if err != nil || !filepath.IsLocal(rel) {
		return fmt.Errorf("profile geodata directory is outside home")
	}
	current := home
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if os.IsNotExist(err) {
			if err = os.Mkdir(current, 0o755); err != nil && !os.IsExist(err) {
				return err
			}
			info, err = os.Lstat(current)
		}
		if err != nil {
			return err
		}
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("invalid profile geodata directory: %s", current)
		}
	}
	return nil
}

func (p *path) profileGeoDataPath(kind GeoDataKind) (string, bool) {
	scope := p.geoProfile.Load()
	if scope == nil || kind >= geoDataKindCount {
		return "", false
	}
	return scope.paths[kind], true
}

// OriginalGeoDataPath resolves the application's shared resource only. It
// never consults the active profile and never changes Mihomo's legacy
// GeositeName/GeoipName/ASNName globals. The host may use this for the global
// settings updater; updating this file must not reload a scoped reader.
func OriginalGeoDataPath(kind GeoDataKind) (string, error) {
	return Path.originalGeoDataPath(kind)
}

func (p *path) originalGeoDataPath(kind GeoDataKind) (string, error) {
	if kind >= geoDataKindCount {
		return "", fmt.Errorf("unknown geodata kind")
	}
	if p.homeDir == "" {
		return "", fmt.Errorf("geodata home directory is unset")
	}
	entries, err := os.ReadDir(p.homeDir)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		if actual, ok := geoDataKindForName(entry.Name()); ok && actual == kind {
			if entry.IsDir() {
				continue
			}
			if !entry.Type().IsRegular() {
				return "", fmt.Errorf("invalid original geodata file: %s", entry.Name())
			}
			return filepath.Join(p.homeDir, entry.Name()), nil
		}
	}
	return filepath.Join(p.homeDir, geoDataNames[kind]), nil
}
