package store

import (
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// A file: URI must have an empty authority. url.URL.String() treats any Path
// that does not start with "/" as an authority, so a Windows drive path such
// as "C:/..." would otherwise render as "file://C:/..." and modernc sqlite
// rejects it with "invalid uri authority: C:". The regression test feeds the
// slashed form of a drive path (the output of filepath.ToSlash) directly so it
// exercises the fix on every platform, including Linux CI where the bug cannot
// be observed through the real filesystem.
func TestFileURIPathHasEmptyAuthority(t *testing.T) {
	cases := []struct {
		name string
		path string
		// want is the resulting file URI path component.
		want string
	}{
		{"unix absolute", "/home/u/project/.atel/events.sqlite", "/home/u/project/.atel/events.sqlite"},
		{"windows drive", filepath.FromSlash("C:/Users/u/project/.atel/events.sqlite"), "/C:/Users/u/project/.atel/events.sqlite"},
		{"windows drive with subdir", filepath.FromSlash("D:/work/a b/.atel/events.sqlite"), "/D:/work/a b/.atel/events.sqlite"},
		{"relative path", filepath.FromSlash("project/.atel/events.sqlite"), "/project/.atel/events.sqlite"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			normalized := fileURIPath(tc.path)
			if normalized != tc.want {
				t.Fatalf("fileURIPath(%q) = %q, want %q", tc.path, normalized, tc.want)
			}
			if !strings.HasPrefix(normalized, "/") {
				t.Fatalf("normalized path %q does not begin with '/'", normalized)
			}
			u := &url.URL{Scheme: "file", Path: normalized}
			rendered := u.String()
			if !strings.HasPrefix(rendered, "file:///") {
				t.Fatalf("rendered URI %q has a nonempty authority (must start with file:///)", rendered)
			}
			parsed, err := url.Parse(rendered)
			if err != nil {
				t.Fatalf("parse %q: %v", rendered, err)
			}
			if parsed.Host != "" {
				t.Fatalf("rendered URI %q has authority %q, want empty", rendered, parsed.Host)
			}
		})
	}
}

// On Windows, verify the real end-to-end construction opens a database at a
// drive-letter path. On Unix this is a no-op because absolute paths are used.
func TestConnectAcceptsPlatformAbsolutePath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "probe.sqlite")
	if runtime.GOOS == "windows" {
		abs, err := filepath.Abs(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(abs, ":") {
			t.Fatalf("expected a drive-letter path on Windows, got %q", abs)
		}
	}
	// mode=rw requires an existing file; Init creates it before connecting.
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := connect(t.Context(), path, true)
	if err != nil {
		t.Fatalf("connect(%q): %v", path, err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
}
