package geodata

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/metacubex/http"
)

func bootstrapResponse(status int, body string, length int64) scopedBootstrapRequest {
	return func(context.Context, string) (*http.Response, error) {
		return &http.Response{
			StatusCode: status, ContentLength: length,
			Body: io.NopCloser(strings.NewReader(body)),
		}, nil
	}
}

func TestScopedBootstrapRetainsOldBytesOnFailure(t *testing.T) {
	for _, test := range []struct {
		name string
		request scopedBootstrapRequest
		validate func(string) error
	}{
		{"http error", bootstrapResponse(404, "new", 3), nil},
		{"partial response", bootstrapResponse(206, "new", 3), nil},
		{"empty", bootstrapResponse(200, "", 0), nil},
		{"oversized declared", bootstrapResponse(200, "new", 20), nil},
		{"oversized stream", bootstrapResponse(200, "0123456789", -1), nil},
		{"truncated", bootstrapResponse(200, "new", 4), nil},
		{"invalid database", bootstrapResponse(200, "new", 3), func(string) error {
			return errors.New("invalid database")
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "GeoIP.dat")
			if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
				t.Fatal(err)
			}
			validate := test.validate
			if validate == nil {
				validate = func(string) error {
					t.Error("invalid response reached validation")
					return nil
				}
			}
			if err := installScopedBootstrap(context.Background(), "unused", path, 8, test.request, validate); err == nil {
				t.Fatal("invalid response was accepted")
			}
			data, err := os.ReadFile(path)
			if err != nil || string(data) != "old" {
				t.Fatalf("old database = %q, %v", data, err)
			}
			entries, err := os.ReadDir(dir)
			if err != nil || len(entries) != 1 {
				t.Fatalf("staging files left behind: %v, %v", entries, err)
			}
		})
	}
}

func TestScopedBootstrapInstallsOnlyValidatedBytes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "GeoSite.dat")
	if err := os.WriteFile(path, []byte("previous-long-content"), 0o600); err != nil {
		t.Fatal(err)
	}
	validate := func(staged string) error {
		if staged == path {
			t.Fatal("validation uses destination directly")
		}
		data, err := os.ReadFile(staged)
		if err != nil || string(data) != "new" {
			t.Fatalf("staged bytes = %q, %v", data, err)
		}
		old, err := os.ReadFile(path)
		if err != nil || string(old) != "previous-long-content" {
			t.Fatalf("destination modified before validation: %q, %v", old, err)
		}
		return nil
	}
	if err := installScopedBootstrap(context.Background(), "unused", path, 8, bootstrapResponse(200, "new", 3), validate); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "new" {
		t.Fatalf("destination = %q, %v", data, err)
	}
}

func TestScopedBootstrapCancellationBeforeRename(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	path := filepath.Join(t.TempDir(), "GeoIP.dat")
	validate := func(string) error {
		cancel()
		return nil
	}
	err := installScopedBootstrap(ctx, "unused", path, 8, bootstrapResponse(200, "new", 3), validate)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("canceled request installed a database: %v", err)
	}
}
