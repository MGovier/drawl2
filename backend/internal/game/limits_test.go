package game

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/png"
	"strings"
	"testing"
)

func pngDataURL(t *testing.T, w, h int) string {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return pngDataURLPrefix + base64.StdEncoding.EncodeToString(buf.Bytes())
}

// hugePNGHeader returns a PNG signature and IHDR chunk claiming w x h pixels,
// with no image data: tiny on the wire, but enormous if fully decoded.
func hugePNGHeader(w, h uint32) []byte {
	var b bytes.Buffer
	b.WriteString("\x89PNG\r\n\x1a\n")
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:], w)
	binary.BigEndian.PutUint32(ihdr[4:], h)
	ihdr[8], ihdr[9] = 8, 6 // 8-bit RGBA
	binary.Write(&b, binary.BigEndian, uint32(len(ihdr)))
	chunk := append([]byte("IHDR"), ihdr...)
	b.Write(chunk)
	binary.Write(&b, binary.BigEndian, crc32.ChecksumIEEE(chunk))
	return b.Bytes()
}

func TestValidDrawing(t *testing.T) {
	huge := pngDataURLPrefix + base64.StdEncoding.EncodeToString(hugePNGHeader(50000, 50000))
	tests := []struct {
		name string
		in   string
		want bool
	}{
		{"empty", "", true},
		{"canvas png", pngDataURL(t, 600, 600), true},
		{"external url", "https://example.com/pixel.png", false},
		{"javascript url", "javascript:alert(1)", false},
		{"svg data url", "data:image/svg+xml;base64,PHN2Zy8+", false},
		{"bad base64", pngDataURLPrefix + "!!!", false},
		{"not a png", pngDataURLPrefix + base64.StdEncoding.EncodeToString([]byte("hello")), false},
		{"huge dimensions", huge, false},
		{"too many bytes", pngDataURLPrefix + strings.Repeat("A", MaxDrawingBytes), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ValidDrawing(tt.in); got != tt.want {
				t.Errorf("ValidDrawing() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		in   string
		n    int
		want string
	}{
		{"hello", 10, "hello"},
		{"hello", 3, "hel"},
		{"héllo wörld", 4, "héll"},
		{"🎨🎨🎨", 2, "🎨🎨"},
		{"", 5, ""},
	}
	for _, tt := range tests {
		if got := Truncate(tt.in, tt.n); got != tt.want {
			t.Errorf("Truncate(%q, %d) = %q, want %q", tt.in, tt.n, got, tt.want)
		}
	}
}

func TestNewHumanPlayer_IDNotDerivedFromToken(t *testing.T) {
	p := NewHumanPlayer("Alice")
	if p.Token == "" || p.ID == "" {
		t.Fatal("expected ID and token")
	}
	if strings.Contains(p.Token, p.ID) {
		t.Errorf("public ID %q is part of secret token %q", p.ID, p.Token)
	}
}

func TestFindPlayerByToken_EmptyNeverMatchesAI(t *testing.T) {
	host := NewHumanPlayer("Host")
	gs := NewGameState("ABCDE", host)
	gs.AddPlayer(gs.NewAIPlayer())
	if p := gs.FindPlayerByToken(""); p != nil {
		t.Errorf("empty token matched player %q", p.Name)
	}
	if p := gs.FindPlayerByToken(host.Token); p != host {
		t.Errorf("host token did not find host")
	}
}
