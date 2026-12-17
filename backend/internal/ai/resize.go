package ai

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"strings"

	"golang.org/x/image/draw"
)

const maxVisionDim = 512

// maxDecodeDim caps the dimensions of an image we are willing to decode, so a
// small PNG that claims huge dimensions can't exhaust memory.
const maxDecodeDim = 4096

// resizeDataURL takes a data:image/png;base64,... string, decodes it,
// resizes if larger than maxVisionDim, and returns a new data URL. Anything
// that isn't a PNG data URL is rejected, so arbitrary URLs are never passed on
// to the vision API.
func resizeDataURL(dataURL string) (string, error) {
	b64, ok := strings.CutPrefix(dataURL, "data:image/png;base64,")
	if !ok {
		return "", fmt.Errorf("not a PNG data URL")
	}

	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return "", fmt.Errorf("decode base64: %w", err)
	}

	cfg, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return "", fmt.Errorf("decode image header: %w", err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxDecodeDim || cfg.Height > maxDecodeDim {
		return "", fmt.Errorf("image dimensions %dx%d out of range", cfg.Width, cfg.Height)
	}

	src, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return "", fmt.Errorf("decode image: %w", err)
	}

	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()

	// Only resize if larger than limit
	if w <= maxVisionDim && h <= maxVisionDim {
		return dataURL, nil
	}

	// Scale preserving aspect ratio
	newW, newH := maxVisionDim, maxVisionDim
	if w > h {
		newH = h * maxVisionDim / w
	} else {
		newW = w * maxVisionDim / h
	}

	dst := image.NewRGBA(image.Rect(0, 0, newW, newH))
	draw.BiLinear.Scale(dst, dst.Bounds(), src, bounds, draw.Over, nil)

	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return "", fmt.Errorf("encode png: %w", err)
	}

	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}
