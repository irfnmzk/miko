package machinetools

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/harness"
)

func pngOf(t *testing.T, width int, height int) []byte {
	t.Helper()
	picture := image.NewRGBA(image.Rect(0, 0, width, height))
	for x := range width {
		picture.Set(x, 0, color.RGBA{R: 200, A: 255})
	}
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, picture); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buffer.Bytes()
}

func TestASmallImageIsSentAsItIs(t *testing.T) {
	original := harness.Image{MimeType: "image/png", Data: pngOf(t, 100, 50)}

	fitted := FitImage(original)

	if !fitted.Fits || fitted.Note != "" || !bytes.Equal(fitted.Image.Data, original.Data) {
		t.Fatalf("a small image changed: %+v", fitted.Note)
	}
}

func TestALargeImageIsShrunkToTwoThousandPixelsWithANote(t *testing.T) {
	fitted := FitImage(harness.Image{MimeType: "image/png", Data: pngOf(t, 4000, 1000)})

	if !fitted.Fits || fitted.Image.MimeType != "image/jpeg" || fitted.shown != image.Pt(2000, 500) {
		t.Fatalf("expected a 2000x500 jpeg, got %v %s", fitted.shown, fitted.Image.MimeType)
	}
	if fitted.Note != "[Image: original 4000x1000, displayed at 2000x500. Multiply coordinates by 2.00 to map to original image.]" {
		t.Fatalf("unexpected note %q", fitted.Note)
	}
}

func TestAnUndecodableImageOverTheLimitIsLeftOut(t *testing.T) {
	fitted := FitImage(harness.Image{MimeType: "image/webp", Data: bytes.Repeat([]byte{1}, maxImageBytes+1)})

	if fitted.Fits || !strings.Contains(fitted.Note, "Image omitted") {
		t.Fatalf("expected the image left out, got %+v", fitted.Note)
	}
}
