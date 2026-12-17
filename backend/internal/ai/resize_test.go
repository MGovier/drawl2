package ai

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/png"
	"testing"
)

func encodePNG(t *testing.T, w, h int) string {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func TestResizeDataURL_Downscales(t *testing.T) {
	out, err := resizeDataURL(encodePNG(t, 1024, 768))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := base64.StdEncoding.DecodeString(out[len("data:image/png;base64,"):])
	cfg, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != maxVisionDim || cfg.Height != 384 {
		t.Errorf("got %dx%d, want %dx384", cfg.Width, cfg.Height, maxVisionDim)
	}
}

func TestResizeDataURL_RejectsNonPNG(t *testing.T) {
	for _, in := range []string{
		"https://example.com/image.png",
		"data:image/svg+xml;base64,PHN2Zy8+",
	} {
		if _, err := resizeDataURL(in); err == nil {
			t.Errorf("resizeDataURL(%q) succeeded, want error", in)
		}
	}
}

func TestResizeDataURL_RejectsHugeDimensions(t *testing.T) {
	var b bytes.Buffer
	b.WriteString("\x89PNG\r\n\x1a\n")
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:], 60000)
	binary.BigEndian.PutUint32(ihdr[4:], 60000)
	ihdr[8], ihdr[9] = 8, 6
	binary.Write(&b, binary.BigEndian, uint32(len(ihdr)))
	chunk := append([]byte("IHDR"), ihdr...)
	b.Write(chunk)
	binary.Write(&b, binary.BigEndian, crc32.ChecksumIEEE(chunk))

	in := "data:image/png;base64," + base64.StdEncoding.EncodeToString(b.Bytes())
	if _, err := resizeDataURL(in); err == nil {
		t.Error("expected huge image to be rejected")
	}
}
