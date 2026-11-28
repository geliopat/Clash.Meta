package constant

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testGeoSources() ProfileGeoSources {
	return ProfileGeoSources{
		GeoIP: "https://example.invalid/ip.dat",
		GeoSite: "https://example.invalid/site.dat",
		MMDB: "https://example.invalid/ip.mmdb",
		ASN: "https://example.invalid/asn.mmdb",
	}
}

func TestProfileGeoDataPaths(t *testing.T) {
	home := t.TempDir()
	one := &path{homeDir: home}
	two := &path{homeDir: home}
	sources := testGeoSources()
	if err := one.configureProfileGeoData(123, sources, true); err != nil {
		t.Fatal(err)
	}
	if err := two.configureProfileGeoData(456, sources, true); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []GeoDataKind{GeoDataIP, GeoDataSite, GeoDataASN} {
		file, ok := one.profileGeoDataPath(kind)
		if !ok {
			t.Fatal("missing private resource")
		}
		want := filepath.Join(home, "profiles", "geodata", "123", geoDataFolders[kind])
		relative, err := filepath.Rel(want, file)
		if err != nil || !filepath.IsLocal(relative) || !strings.HasSuffix(file, geoDataNames[kind]) {
			t.Fatalf("resource outside expected path: %s", file)
		}
		other, _ := two.profileGeoDataPath(GeoDataKind(kind))
		if other == file {
			t.Fatal("profiles share resource file")
		}
		if info, err := os.Stat(filepath.Dir(file)); err != nil || !info.IsDir() {
			t.Fatalf("missing scoped directory: %v", err)
		}
		original, err := one.originalGeoDataPath(GeoDataKind(kind))
		if err != nil || original != filepath.Join(home, geoDataNames[kind]) {
			t.Fatalf("original path changed: %s %v", original, err)
		}
		if _, err := os.Stat(file); !os.IsNotExist(err) {
			t.Fatalf("scope must not copy or download files: %v", err)
		}
	}
	if _, ok := one.profileGeoDataPath(GeoDataMMDB); ok {
		t.Fatal("inactive MMDB must not be private")
	}
	if one.GetAssetLocation("GeoSite.dat") != one.GeoSite() ||
		one.GetAssetLocation("GeoIP.dat") != one.GeoIP() {
		t.Fatal("loader and updater paths differ")
	}
	if filepath.Clean(one.GetAssetLocation("other.dat")) != filepath.Join(home, "other.dat") {
		t.Fatal("unrelated asset was moved")
	}
}

func TestProfileGeoDataSourceIsolation(t *testing.T) {
	home := t.TempDir()
	one := &path{homeDir: home}
	two := &path{homeDir: home}
	sources := testGeoSources()
	if err := one.configureProfileGeoData(123, sources, true); err != nil {
		t.Fatal(err)
	}
	if err := one.configureProfileGeoData(123, sources, true); err != nil {
		t.Fatal("same scope must be idempotent:", err)
	}
	sources.GeoIP += "?revision=2"
	if err := one.configureProfileGeoData(123, sources, true); err == nil {
		t.Fatal("live scope change was accepted")
	}
	if err := two.configureProfileGeoData(123, sources, true); err != nil {
		t.Fatal(err)
	}
	if one.GeoIP() == two.GeoIP() || one.GeoSite() != two.GeoSite() ||
		one.MMDB() != two.MMDB() || one.ASN() != two.ASN() {
		t.Fatal("source change must isolate only the changed resource")
	}
}

func TestProfileGeoDataRejectsInvalidScope(t *testing.T) {
	home := t.TempDir()
	p := &path{homeDir: home}
	if err := p.configureProfileGeoData(0, testGeoSources(), true); err == nil {
		t.Fatal("invalid profile id accepted")
	}
	if err := os.WriteFile(filepath.Join(home, "profiles"), []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := p.configureProfileGeoData(1, testGeoSources(), false); err == nil {
		t.Fatal("obstructed directory accepted")
	}
	if _, ok := p.profileGeoDataPath(GeoDataIP); ok {
		t.Fatal("failed initialization changed active paths")
	}
}

func TestProfileGeoDataMissingSourcesUseOriginals(t *testing.T) {
	home := t.TempDir()
	p := &path{homeDir: home}
	if err := p.configureProfileGeoData(1, ProfileGeoSources{}, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, "profiles")); !os.IsNotExist(err) {
		t.Fatal("a profile without sources must not create private directories")
	}
	for kind, actual := range []string{p.GeoIP(), p.GeoSite(), p.MMDB(), p.ASN()} {
		if _, ok := p.profileGeoDataPath(GeoDataKind(kind)); ok {
			t.Fatal("missing source is not private")
		}
		original, err := p.originalGeoDataPath(GeoDataKind(kind))
		if err != nil || filepath.Clean(actual) != filepath.Clean(original) {
			t.Fatalf("expected original path: %s != %s (%v)", actual, original, err)
		}
	}
}

func TestProfileGeoDataMixedPathsPreserveSharedAliases(t *testing.T) {
	home := t.TempDir()
	p := &path{homeDir: home}
	shared := filepath.Join(home, "Country.mmdb")
	if err := os.WriteFile(shared, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	sources := ProfileGeoSources{GeoSite: "https://example.invalid/site.dat"}
	if err := p.configureProfileGeoData(7, sources, false); err != nil {
		t.Fatal(err)
	}
	if p.MMDB() != shared || p.GetAssetLocation("geoip.metadb") != shared {
		t.Fatal("shared alias was not preserved")
	}
	if p.GetAssetLocation("GeoSite.dat") != p.GeoSite() || p.GeoSite() == filepath.Join(home, "GeoSite.dat") {
		t.Fatal("private GeoSite did not override shared path")
	}
	if _, err := os.Stat(p.GeoSite()); !os.IsNotExist(err) {
		t.Fatal("private resource must not silently copy a shared file")
	}
}

func TestProfileGeoDataSelectsOnlyActiveFormat(t *testing.T) {
	for _, mode := range []bool{true, false} {
		p := &path{homeDir: t.TempDir()}
		sources := ProfileGeoSources{GeoIP: "https://example.invalid/ip.dat", MMDB: "https://example.invalid/ip.mmdb"}
		if err := p.configureProfileGeoData(42, sources, mode); err != nil {
			t.Fatal(err)
		}
		kinds := ProfileGeoDataKinds(sources, mode)
		if len(kinds) != 1 {
			t.Fatalf("unexpected resource list: %v", kinds)
		}
		_, ip := p.profileGeoDataPath(GeoDataIP)
		_, mmdb := p.profileGeoDataPath(GeoDataMMDB)
		if ip != mode || mmdb == mode {
			t.Fatal("wrong private IP format")
		}
		if _, ok := p.profileGeoDataPath(GeoDataSite); ok {
			t.Fatal("unspecified GeoSite was made private")
		}
		if _, ok := p.profileGeoDataPath(GeoDataASN); ok {
			t.Fatal("unspecified ASN was made private")
		}
	}
}

func TestOriginalGeoDataPathPreservesExistingMMDBName(t *testing.T) {
	home := t.TempDir()
	file := filepath.Join(home, "Country.mmdb")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	p := &path{homeDir: home}
	if err := p.configureProfileGeoData(1, testGeoSources(), false); err != nil {
		t.Fatal(err)
	}
	original, err := p.originalGeoDataPath(GeoDataMMDB)
	if err != nil || original != file || original == p.MMDB() {
		t.Fatalf("incorrect shared MMDB path: %s %v", original, err)
	}
}
