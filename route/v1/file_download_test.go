package v1

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
)

func download(t *testing.T, format string, files ...string) []byte {
	t.Helper()
	q := url.Values{"format": {format}, "files": {strings.Join(files, ",")}}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?"+q.Encode(), nil)
	if err := GetDownloadFile(echo.New().NewContext(req, rec)); err != nil {
		t.Fatal(err)
	}
	return rec.Body.Bytes()
}

// unpack returns entry name -> content; directories end in "/" and have no content
func unpack(t *testing.T, format string, data []byte) map[string]string {
	t.Helper()
	got := map[string]string{}
	add := func(name string, r io.Reader) {
		b, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		if _, dup := got[name]; dup {
			t.Errorf("duplicate entry %q", name)
		}
		if path.IsAbs(name) || strings.Contains("/"+name+"/", "/../") {
			t.Errorf("entry %q escapes the archive", name)
		}
		got[name] = string(b)
	}
	if format == "" || format == "zip" {
		zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range zr.File {
			r, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			add(f.Name, r)
		}
		return got
	}
	var r io.Reader = bytes.NewReader(data)
	if format == "targz" {
		gz, err := gzip.NewReader(r)
		if err != nil {
			t.Fatal(err)
		}
		r = gz
	}
	tr := tar.NewReader(r)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return got
		}
		if err != nil {
			t.Fatal(err)
		}
		add(h.Name, tr)
	}
}

func check(t *testing.T, got, want map[string]string) {
	t.Helper()
	for name, body := range want {
		if b, ok := got[name]; !ok || b != body {
			t.Errorf("entry %q: present=%v content=%q, want %q", name, ok, b, body)
		}
	}
	for name := range got {
		if _, ok := want[name]; !ok {
			t.Errorf("unexpected entry %q", name)
		}
	}
}

func write(t *testing.T, p, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o640); err != nil {
		t.Fatal(err)
	}
}

func TestDownloadFolder(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "folder")
	outside := filepath.Join(root, "outside")
	write(t, filepath.Join(dir, "ünï 测试.txt"), "unicode")
	write(t, filepath.Join(dir, "sub/deeper/b.txt"), strings.Repeat("b", 100000))
	write(t, filepath.Join(dir, "photo.jpg"), "jpg")
	write(t, filepath.Join(outside, "o.txt"), "outside")
	if err := os.Mkdir(filepath.Join(dir, "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	// links are followed, broken ones skipped
	for name, target := range map[string]string{
		"filelink": filepath.Join(outside, "o.txt"), "dirlink": "../outside", "broken": "nowhere",
	} {
		if err := os.Symlink(target, filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	want := map[string]string{
		"ünï 测试.txt": "unicode", "sub/": "", "sub/deeper/": "", "sub/deeper/b.txt": strings.Repeat("b", 100000),
		"photo.jpg": "jpg", "empty/": "", "filelink": "outside", "dirlink/": "", "dirlink/o.txt": "outside",
	}
	for _, format := range []string{"", "zip", "tar", "targz"} {
		t.Run("format="+format, func(t *testing.T) {
			check(t, unpack(t, format, download(t, format, dir)), want)
		})
	}
}

func TestDownloadSelection(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "a.txt"), "a")
	write(t, filepath.Join(root, "d/b.txt"), "b")
	check(t, unpack(t, "zip", download(t, "zip", root+"/a.txt", root+"/d")),
		map[string]string{"a.txt": "a", "d/": "", "d/b.txt": "b"})
	// a path that is not clean must not put ".." or the server's directories into entry names
	for _, format := range []string{"zip", "tar"} {
		check(t, unpack(t, format, download(t, format, root+"/d/../a.txt", root+"/d/b.txt")),
			map[string]string{"a.txt": "a", "d/b.txt": "b"})
	}
}

func TestDownloadKeepsModesAndStoresCompressedTypes(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "a.txt"), "a")
	write(t, filepath.Join(root, "b.MP4"), "b")
	data := download(t, "zip", root)
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	methods := map[string]uint16{"a.txt": zip.Deflate, "b.MP4": zip.Store}
	for _, f := range zr.File {
		if f.Method != methods[f.Name] || f.Mode().Perm() != 0o640 {
			t.Errorf("%s: method %d mode %v", f.Name, f.Method, f.Mode())
		}
	}
	h, err := tar.NewReader(bytes.NewReader(download(t, "tar", root))).Next()
	if err != nil || h.Mode&0o777 != 0o640 {
		t.Fatalf("tar header %+v, err %v", h, err)
	}
}

func TestDownloadSingleFileIsSentAsIs(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "a.txt"), "plain")
	if got := string(download(t, "", root+"/a.txt")); got != "plain" {
		t.Errorf("got %q", got)
	}
}

func TestDownloadUnknownFormat(t *testing.T) {
	if got := string(download(t, "rar", t.TempDir())); !strings.Contains(got, `"success"`) {
		t.Errorf("got %q", got)
	}
}
