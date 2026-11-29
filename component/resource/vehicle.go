package resource

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/metacubex/mihomo/common/utils"
	mihomoHttp "github.com/metacubex/mihomo/component/http"
	"github.com/metacubex/mihomo/component/profile/cachefile"
	C "github.com/metacubex/mihomo/constant"
	P "github.com/metacubex/mihomo/constant/provider"

	"github.com/metacubex/http"
)

const (
	DefaultHttpTimeout = time.Second * 20

	fileMode os.FileMode = 0o666
	dirMode  os.FileMode = 0o755
)

var (
	etag = false
)

func ETag() bool {
	return etag
}

func SetETag(b bool) {
	etag = b
}

func safeWrite(path string, buf []byte) error {
	dir := filepath.Dir(path)

	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.MkdirAll(dir, dirMode); err != nil {
			return err
		}
	}

	return os.WriteFile(path, buf, fileMode)
}

type FileVehicle struct {
	path string
}

func (f *FileVehicle) Type() P.VehicleType {
	return P.File
}

func (f *FileVehicle) Path() string {
	return f.path
}

func (f *FileVehicle) Url() string {
	return "file://" + f.path
}

func (f *FileVehicle) Read(ctx context.Context, oldHash utils.HashType) (buf []byte, hash utils.HashType, err error) {
	buf, err = os.ReadFile(f.path)
	if err != nil {
		return
	}
	hash = utils.MakeHash(buf)
	return
}

func (f *FileVehicle) Proxy() string {
	return ""
}

func (f *FileVehicle) Write(buf []byte) error {
	return safeWrite(f.path, buf)
}

func NewFileVehicle(path string) *FileVehicle {
	return &FileVehicle{path: path}
}

type HTTPVehicle struct {
	url       string
	path      string
	proxy     string
	header    http.Header
	timeout   time.Duration
	sizeLimit int64
	inRead    func(response *http.Response)
	provider  P.ProxyProvider
}

func (h *HTTPVehicle) Url() string {
	return h.url
}

func (h *HTTPVehicle) Type() P.VehicleType {
	return P.HTTP
}

func (h *HTTPVehicle) Path() string {
	return h.path
}

func (h *HTTPVehicle) Proxy() string {
	return h.proxy
}

func (h *HTTPVehicle) Write(buf []byte) error {
	if C.ProfileGeoDataConfigured() {
		return writeScopedHTTPVehicle(h.path, buf)
	}
	return safeWrite(h.path, buf)
}

func (h *HTTPVehicle) SetInRead(fn func(response *http.Response)) {
	h.inRead = fn
}

// HTTPVehicleRequest lets the host retain its existing per-request TLS and
// routing policy while sharing the native ETag and hash implementation.
type HTTPVehicleRequest func(context.Context, string, http.Header) (*http.Response, error)

var ErrHTTPVehicleTooLarge = errors.New("download exceeds the size limit")

type httpVehicleETagCache interface {
	GetETagWithHash(string) cachefile.EtagWithHash
	SetETagWithHash(string, cachefile.EtagWithHash)
}

func (h *HTTPVehicle) Read(ctx context.Context, oldHash utils.HashType) ([]byte, utils.HashType, error) {
	return h.read(ctx, oldHash, h.providerRequest(), h.providerStrictLimit(), currentHTTPVehicleETagCache)
}

// readForProvider defers response metadata and ETag publication until the
// Fetcher accepts the payload. Host-managed and legacy reads stay compatible.
// ScopedCacheIdentity includes all explicit request inputs that may select a
// different representation or quota. Credentials are never stored in keys.
func (h *HTTPVehicle) ScopedCacheIdentity(profileID int64) string {
	data, _ := json.Marshal(struct {
		ProfileID int64
		URL, Path, Proxy string
		Header http.Header
	}{profileID, h.url, h.path, h.proxy, h.header})
	sum := sha256.Sum256(data)
	return fmt.Sprintf("flclashz-http:%x", sum)
}

type scopedHTTPETagCache struct {
	httpVehicleETagCache
	key string
}

func (c scopedHTTPETagCache) GetETagWithHash(_ string) cachefile.EtagWithHash {
	return c.httpVehicleETagCache.GetETagWithHash(c.key)
}

func (c scopedHTTPETagCache) SetETagWithHash(_ string, value cachefile.EtagWithHash) {
	c.httpVehicleETagCache.SetETagWithHash(c.key, value)
}

func (h *HTTPVehicle) readForProvider(ctx context.Context, oldHash utils.HashType) ([]byte, utils.HashType, func(), error) {
	var accept func()
	key := h.ScopedCacheIdentity(C.ProfileGeoDataID())
	cache := func() httpVehicleETagCache {
		if c := currentHTTPVehicleETagCache(); c != nil {
			return scopedHTTPETagCache{httpVehicleETagCache: c, key: key}
		}
		return nil
	}
	buf, hash, err := h.readDeferred(ctx, oldHash, h.providerRequest(), h.providerStrictLimit(), cache, &accept)
	return buf, hash, accept, err
}

func (h *HTTPVehicle) providerStrictLimit() bool {
	return C.ProfileGeoDataConfigured() && h.sizeLimit > 0 && h.sizeLimit < math.MaxInt64
}

func (h *HTTPVehicle) providerRequest() HTTPVehicleRequest {
	scoped := C.ProfileGeoDataConfigured()
	return func(ctx context.Context, url string, header http.Header) (*http.Response, error) {
		options := []mihomoHttp.Option{mihomoHttp.WithSpecialProxy(h.proxy)}
		if scoped {
			options = append(options, mihomoHttp.WithRequiredTunnel())
		}
		return mihomoHttp.HttpRequest(ctx, url, http.MethodGet, header, nil, options...)
	}
}

// ReadWithRequest is the bounded, non-truncating variant for host-managed
// resources. It does not write the target file or change native provider
// behavior. A 304 returns nil bytes and the supplied old hash.
func (h *HTTPVehicle) ReadWithRequest(ctx context.Context, oldHash utils.HashType, request HTTPVehicleRequest) ([]byte, utils.HashType, error) {
	if request == nil || h.sizeLimit <= 0 || h.sizeLimit == math.MaxInt64 {
		return nil, utils.HashType{}, errors.New("invalid bounded HTTP vehicle request")
	}
	return h.read(ctx, oldHash, request, true, currentHTTPVehicleETagCache)
}

// Lazily obtain the cache, preserving the legacy provider behavior of not
// opening cache.db before a conditional request or a successful read.
func currentHTTPVehicleETagCache() httpVehicleETagCache {
	if etag {
		return cachefile.Cache()
	}
	return nil
}

func (h *HTTPVehicle) read(ctx context.Context, oldHash utils.HashType, request HTTPVehicleRequest, strictLimit bool, cache func() httpVehicleETagCache) ([]byte, utils.HashType, error) {
	return h.readDeferred(ctx, oldHash, request, strictLimit, cache, nil)
}

func (h *HTTPVehicle) readDeferred(ctx context.Context, oldHash utils.HashType, request HTTPVehicleRequest, strictLimit bool, cache func() httpVehicleETagCache, accept *func()) (buf []byte, hash utils.HashType, err error) {
	ctx, cancel := context.WithTimeout(ctx, h.timeout)
	defer cancel()
	header := h.header
	if accept != nil {
		header = header.Clone()
		// Only our hash-backed validator may produce an accepted 304.
		for name := range header {
			if strings.EqualFold(name, "If-None-Match") || strings.EqualFold(name, "If-Modified-Since") {
				delete(header, name)
			}
		}
	}
	setIfNoneMatch := false
	if oldHash.IsValid() {
		var etagWithHash cachefile.EtagWithHash
		if c := cache(); c != nil {
			etagWithHash = c.GetETagWithHash(h.url)
		}
		if oldHash.Equal(etagWithHash.Hash) && etagWithHash.ETag != "" {
			if header == nil {
				header = http.Header{}
			} else {
				header = header.Clone()
			}
			header.Set("If-None-Match", etagWithHash.ETag)
			setIfNoneMatch = true
		}
	}
	resp, err := request(ctx, h.url, header)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	if err := ctx.Err(); err != nil {
		return nil, utils.HashType{}, err
	}
	scoped := C.ProfileGeoDataConfigured()
	if h.inRead != nil && !scoped {
		h.inRead(resp)
	}
	// The deferred callback must not capture the short-lived HTTP timeout
	// context: it is canceled when this read returns. Fetcher fences accept
	// with its own lifetime and successful installation.
	notifyScopedRead := func() {
		if scoped && h.inRead != nil {
			h.inRead(resp)
		}
	}
	publish := func(commit func()) {
		if accept != nil {
			*accept = commit
		} else if ctx.Err() == nil {
			commit()
		}
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		if setIfNoneMatch && resp.StatusCode == http.StatusNotModified {
			publish(notifyScopedRead)
			return nil, oldHash, nil
		}
		err = errors.New(resp.Status)
		return
	}
	if accept != nil && resp.StatusCode != http.StatusOK {
		return nil, utils.HashType{}, errors.New("incomplete provider HTTP response: " + resp.Status)
	}
	var reader io.Reader = resp.Body
	if strictLimit {
		if resp.ContentLength > h.sizeLimit {
			return nil, utils.HashType{}, ErrHTTPVehicleTooLarge
		}
		reader = io.LimitReader(reader, h.sizeLimit+1)
	} else if h.sizeLimit > 0 {
		reader = io.LimitReader(reader, h.sizeLimit)
	}
	buf, err = io.ReadAll(reader)
	if err != nil {
		return
	}
	if strictLimit && int64(len(buf)) > h.sizeLimit {
		return nil, utils.HashType{}, ErrHTTPVehicleTooLarge
	}
	if accept != nil && resp.ContentLength >= 0 && int64(len(buf)) != resp.ContentLength {
		return nil, utils.HashType{}, io.ErrUnexpectedEOF
	}
	if err := ctx.Err(); err != nil {
		return nil, utils.HashType{}, err
	}
	hash = utils.MakeHash(buf)
	publish(func() {
		notifyScopedRead()
		if c := cache(); c != nil {
			c.SetETagWithHash(h.url, cachefile.EtagWithHash{
				Hash: hash,
				ETag: resp.Header.Get("ETag"),
				Time: time.Now(),
			})
		}
	})
	return
}

func NewHTTPVehicle(url string, path string, proxy string, header http.Header, timeout time.Duration, sizeLimit int64) *HTTPVehicle {
	return &HTTPVehicle{
		url:       url,
		path:      path,
		proxy:     proxy,
		header:    header,
		timeout:   timeout,
		sizeLimit: sizeLimit,
	}
}
