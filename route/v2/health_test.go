package v2

import (
	"archive/zip"
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestHealthLogsZip(t *testing.T) {
	const dir = "/var/log/casaos" // fixed in the handler: only run where it is ours to create (CI, containers)
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Skip(dir + " exists")
	}
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Skip(err)
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(dir+"/casaos.log", []byte("line"), 0o600); err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	c := echo.New().NewContext(httptest.NewRequest(http.MethodGet, "/", nil), rec)
	if err := (&CasaOS{}).GetHealthlogs(c); err != nil {
		t.Fatal(err)
	}
	if got := rec.Header().Get("Content-Disposition"); got != "attachment; filename*=utf-8''casaos.zip" {
		t.Errorf("Content-Disposition %q", got)
	}
	zr, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
	if err != nil || len(zr.File) != 1 || zr.File[0].Name != "casaos.log" {
		t.Fatalf("zip %+v, err %v", zr, err)
	}
	f, err := zr.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := io.ReadAll(f); string(b) != "line" {
		t.Errorf("content %q", b)
	}
}
