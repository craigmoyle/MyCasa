package file

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"
)

func thumbnail(t *testing.T, name string, data []byte) (image.Image, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	thumb, err := GetImage(path, 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	img, format, err := image.Decode(bytes.NewReader(thumb))
	if err != nil {
		t.Fatal(err)
	}
	return img, format
}

func encoded(t *testing.T, w, h int, c color.Color, enc func(io.Writer, image.Image) error) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	buf := bytes.Buffer{}
	if err := enc(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func jpegEncode(w io.Writer, m image.Image) error { return jpeg.Encode(w, m, nil) }

func TestThumbnailKeepsFormatAndScales(t *testing.T) {
	red := color.NRGBA{R: 255, A: 255}
	for name, c := range map[string]struct {
		format string
		enc    func(io.Writer, image.Image) error
	}{
		"a.jpg":  {"jpeg", jpegEncode},
		"a.JPEG": {"jpeg", jpegEncode},
		"a.png":  {"png", png.Encode},
		"a.gif":  {"gif", func(w io.Writer, m image.Image) error { return gif.Encode(w, m, nil) }},
		"a.bmp":  {"bmp", bmp.Encode},
		"a.tif":  {"tiff", func(w io.Writer, m image.Image) error { return tiff.Encode(w, m, nil) }},
		"a.tiff": {"tiff", func(w io.Writer, m image.Image) error { return tiff.Encode(w, m, nil) }},
		"a.dat":  {"png", png.Encode},  // unknown extension
		"b.jpg":  {"jpeg", png.Encode}, // the extension picks the output, the content the decoder
		"c.png":  {"png", jpegEncode},
	} {
		t.Run(name, func(t *testing.T) {
			img, format := thumbnail(t, name, encoded(t, 300, 200, red, c.enc))
			if format != c.format || img.Bounds().Dx() != 100 || img.Bounds().Dy() != 67 {
				t.Fatalf("%s %v", format, img.Bounds())
			}
			r, g, b, _ := img.At(50, 30).RGBA()
			if r>>8 < 250 || g>>8 > 5 || b>>8 > 5 {
				t.Errorf("colour %d %d %d", r>>8, g>>8, b>>8)
			}
		})
	}
}

func TestThumbnailSizeEdges(t *testing.T) {
	for _, c := range []struct{ w, h, wantH int }{{10, 20, 200}, {1000, 1, 1}, {100, 50, 50}} {
		img, _ := thumbnail(t, "a.png", encoded(t, c.w, c.h, color.White, png.Encode))
		if img.Bounds().Dx() != 100 || img.Bounds().Dy() != c.wantH {
			t.Errorf("%dx%d: %v", c.w, c.h, img.Bounds())
		}
	}
}

func TestThumbnailKeepsTransparency(t *testing.T) {
	img, _ := thumbnail(t, "a.png", encoded(t, 300, 200, color.NRGBA{G: 200, A: 128}, png.Encode))
	got := color.NRGBAModel.Convert(img.At(50, 30)).(color.NRGBA)
	if got.A < 126 || got.A > 130 || got.G < 197 || got.G > 203 {
		t.Errorf("%+v", got)
	}
}

// The EXIF orientation tag is not applied: the thumbnail has the stored pixel layout.
func TestThumbnailIgnoresOrientation(t *testing.T) {
	plain := encoded(t, 300, 200, color.White, jpegEncode)
	app1 := []byte("\xff\xe1\x00\x22Exif\x00\x00MM\x00\x2a\x00\x00\x00\x08" +
		"\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x06\x00\x00\x00\x00\x00\x00")
	data := append(append(append([]byte{}, plain[:2]...), app1...), plain[2:]...)
	img, _ := thumbnail(t, "a.jpg", data)
	if img.Bounds().Dx() != 100 || img.Bounds().Dy() != 67 {
		t.Errorf("%v", img.Bounds())
	}
}

// The Files app asks for thumbnails of WebP pictures, which can be read but not written: the thumbnail is a PNG.
func TestThumbnailOfWebP(t *testing.T) {
	webp, err := base64.StdEncoding.DecodeString("UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA==") // 1x1, lossless
	if err != nil {
		t.Fatal(err)
	}
	img, format := thumbnail(t, "picture.webp", webp)
	if format != "png" || img.Bounds().Dx() != 100 || img.Bounds().Dy() != 100 {
		t.Fatalf("%s %v", format, img.Bounds())
	}
}
