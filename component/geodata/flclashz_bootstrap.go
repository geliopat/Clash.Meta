package geodata

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	mihomoHttp "github.com/metacubex/mihomo/component/http"
	"github.com/metacubex/mihomo/component/mmdb"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/listener/inner"
	"github.com/metacubex/mihomo/log"

	"github.com/metacubex/http"
)

// Same upper bound as the host's validated geodata downloader.
const scopedBootstrapLimit int64 = 128 << 20

type scopedBootstrapRequest func(context.Context, string) (*http.Response, error)

// Before the first native config is parsed its rules do not exist yet.
// Allow the existing bootstrap transport only in that case. Once INNER
// exists, never silently replace a failed routed connection with DIRECT.
func requestScopedBootstrap(ctx context.Context, source string) (*http.Response, error) {
	if inner.GetTunnel() == nil {
		log.Infoln("[GEO] initial database bootstrap before INNER routing is available")
		return mihomoHttp.HttpRequest(ctx, source, http.MethodGet, nil, nil)
	}
	return mihomoHttp.HttpRequest(ctx, source, http.MethodGet, nil, nil, mihomoHttp.WithRequiredTunnel())
}

func validateScopedBootstrap(kind C.GeoDataKind, path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > scopedBootstrapLimit {
		return errors.New("invalid geodata file type or size")
	}
	switch kind {
	case C.GeoDataMMDB, C.GeoDataASN:
		if !mmdb.Verify(path) {
			return errors.New("invalid MaxMind database")
		}
		return nil
	case C.GeoDataIP, C.GeoDataSite:
		// Use the same validation as the host, without populating global
		// matcher caches from a file that has not yet been committed.
		loader, err := GetGeoDataLoader("standard")
		if err != nil {
			return err
		}
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()
		data, err := io.ReadAll(io.LimitReader(file, scopedBootstrapLimit+1))
		if err != nil {
			return err
		}
		if int64(len(data)) > scopedBootstrapLimit {
			return errors.New("geodata file exceeds size limit")
		}
		if kind == C.GeoDataIP {
			_, err = loader.LoadIPByBytes(data, "cn")
		} else {
			_, err = loader.LoadSiteByBytes(data, "cn")
		}
		return err
	default:
		return errors.New("unknown geodata kind")
	}
}

// Download into the destination directory, validate before rename, and
// retain the old bytes on any HTTP, write, validation or cancellation error.
func installScopedBootstrap(ctx context.Context, source, path string, limit int64,
	request scopedBootstrapRequest, validate func(string) error) error {
	if path == "" || limit <= 0 || limit > scopedBootstrapLimit {
		return errors.New("invalid geodata bootstrap target")
	}
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() {
			return errors.New("geodata target is not a regular file")
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	resp, err := request(ctx, source)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("geodata bootstrap HTTP status %d", resp.StatusCode)
	}
	if resp.ContentLength > limit {
		return errors.New("geodata download exceeds size limit")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".bootstrap-*.tmp")
	if err != nil {
		return err
	}
	staged := file.Name()
	defer os.Remove(staged)
	n, err := io.Copy(file, io.LimitReader(resp.Body, limit+1))
	if err == nil && (n == 0 || n > limit) {
		err = errors.New("empty or oversized geodata download")
	}
	if err == nil && resp.ContentLength >= 0 && n != resp.ContentLength {
		err = io.ErrUnexpectedEOF
	}
	if err == nil {
		err = file.Chmod(0o644)
	}
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := validate(staged); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.Rename(staged, path)
}

func ensureScopedBootstrap(kind C.GeoDataKind, source, path string, initialized bool) error {
	if path == "" {
		return errors.New("scoped geodata path unavailable")
	}
	validate := func(file string) error { return validateScopedBootstrap(kind, file) }
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() {
			return errors.New("scoped geodata target is not a regular file")
		}
		if initialized && info.Size() > 0 && info.Size() <= scopedBootstrapLimit {
			return nil
		}
		if err := validate(path); err == nil {
			return nil
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	return installScopedBootstrap(ctx, source, path, scopedBootstrapLimit, requestScopedBootstrap, validate)
}
