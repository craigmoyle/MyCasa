package file

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// The Files app asks for thumbnails of WebP pictures; imaging can neither read nor write that format by itself.
func TestThumbnailOfWebP(t *testing.T) {
	webp, err := base64.StdEncoding.DecodeString("UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA==") // 1x1, lossless
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "picture.webp")
	if err := os.WriteFile(path, webp, 0o600); err != nil {
		t.Fatal(err)
	}
	thumb, err := GetImage(path, 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(thumb))
	if err != nil || cfg.Width != 100 {
		t.Fatalf("width %d, err %v", cfg.Width, err)
	}
}
