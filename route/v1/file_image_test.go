package v1

import (
	"bytes"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/IceWhaleTech/CasaOS/pkg/utils/file"
	"github.com/labstack/echo/v4"
)

func TestGetFileImageThumbnailSendsOnlyTheThumbnail(t *testing.T) {
	path := filepath.Join(t.TempDir(), "photo.png")
	buf := bytes.Buffer{}
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 300, 200))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	thumb, err := file.GetImage(path, 100, 0)
	if err != nil {
		t.Fatal(err)
	}

	get := func(kind string) []byte {
		req := httptest.NewRequest(http.MethodGet, "/?type="+kind+"&path="+url.QueryEscape(path), nil)
		rec := httptest.NewRecorder()
		if err := GetFileImage(echo.New().NewContext(req, rec)); err != nil {
			t.Fatal(err)
		}
		return rec.Body.Bytes()
	}

	if got := get("thumbnail"); !bytes.Equal(got, thumb) {
		t.Errorf("thumbnail response is %d bytes, thumbnail is %d", len(got), len(thumb))
	}
	if got := get("original"); !bytes.Equal(got, buf.Bytes()) {
		t.Errorf("original response is %d bytes, file is %d", len(got), buf.Len())
	}
}
