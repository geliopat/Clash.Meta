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
	if err := one.configureProfileGeoData(123, sources); err != nil {
		t.Fatal(err)
	}
	if err := two.configureProfileGeoData(456, sources); err != nil {
		t.Fatal(err)
	}
	for kind, file := range []string{one.GeoIP(), one.GeoSite(), one.MMDB(), one.ASN()} {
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
	if err := one.configureProfileGeoData(123, sources); err != nil {
		t.Fatal(err)
	}
	if err := one.configureProfileGeoData(123, sources); err != nil {
		t.Fatal("same scope must be idempotent:", err)
	}
	sources.GeoIP += "?revision=2"
	if err := one.configureProfileGeoData(123, sources); err == nil {
		t.Fatal("live scope change was accepted")
	}
	if err := two.configureProfileGeoData(123, sources); err != nil {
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
	if err := p.configureProfileGeoData(0, testGeoSources()); err == nil {
		t.Fatal("invalid profile id accepted")
	}
	if err := p.configureProfileGeoData(1, ProfileGeoSources{}); err == nil {
		t.Fatal("unresolved source accepted")
	}
	if err := os.WriteFile(filepath.Join(home, "profiles"), []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := p.configureProfileGeoData(1, testGeoSources()); err == nil {
		t.Fatal("obstructed directory accepted")
	}
	if _, ok := p.profileGeoDataPath(GeoDataIP); ok {
		t.Fatal("failed initialization changed active paths")
	}
}

func TestOriginalGeoDataPathPreservesExistingMMDBName(t *testing.T) {
	home := t.TempDir()
	file := filepath.Join(home, "Country.mmdb")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	p := &path{homeDir: home}
	if err := p.configureProfileGeoData(1, testGeoSources()); err != nil {
		t.Fatal(err)
	}
	original, err := p.originalGeoDataPath(GeoDataMMDB)
	if err != nil || original != file || original == p.MMDB() {
		t.Fatalf("incorrect shared MMDB path: %s %v", original, err)
	}
}
