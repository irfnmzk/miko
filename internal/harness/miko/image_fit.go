package miko

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"strings"

	_ "image/gif"
	_ "image/png"

	"github.com/irfnmzk/miko/internal/harness"
)

const (
	maxImageSide  = 2000
	maxImageBytes = 3_300_000
)

var jpegQualities = []int{85, 70, 55, 40}

type fittedImage struct {
	image    harness.Image
	note     string
	fits     bool
	original image.Point
	shown    image.Point
}

func fitImage(original harness.Image) fittedImage {
	decoded, _, err := image.Decode(bytes.NewReader(original.Data))
	if err != nil {
		return fitUndecodable(original)
	}
	size := decoded.Bounds().Size()
	if size.X <= maxImageSide && size.Y <= maxImageSide && len(original.Data) <= maxImageBytes {
		return fittedImage{image: original, fits: true, original: size, shown: size}
	}
	scaled := scaleToFit(decoded, maxImageSide)
	for _, quality := range jpegQualities {
		encoded, err := encodeJPEG(scaled, quality)
		if err == nil && len(encoded) <= maxImageBytes {
			fitted := fittedImage{image: harness.Image{MimeType: "image/jpeg", Data: encoded}, fits: true, original: size, shown: scaled.Bounds().Size()}
			fitted.note = resizeNote(fitted)
			return fitted
		}
	}
	return fittedImage{note: "[Image omitted: could not be resized below the inline image size limit.]"}
}

func fitUndecodable(original harness.Image) fittedImage {
	if len(original.Data) <= maxImageBytes {
		return fittedImage{image: original, fits: true}
	}
	return fittedImage{note: "[Image omitted: could not be resized below the inline image size limit.]"}
}

func resizeNote(fitted fittedImage) string {
	if fitted.original == fitted.shown {
		return ""
	}
	scale := float64(fitted.original.X) / float64(fitted.shown.X)
	return fmt.Sprintf("[Image: original %dx%d, displayed at %dx%d. Multiply coordinates by %.2f to map to original image.]",
		fitted.original.X, fitted.original.Y, fitted.shown.X, fitted.shown.Y, scale)
}

func scaleToFit(source image.Image, limit int) *image.RGBA {
	size := source.Bounds().Size()
	width, height := size.X, size.Y
	if width > limit || height > limit {
		if width >= height {
			height = max(1, height*limit/width)
			width = limit
		} else {
			width = max(1, width*limit/height)
			height = limit
		}
	}
	return scaleOnWhite(source, width, height)
}

func scaleOnWhite(source image.Image, width int, height int) *image.RGBA {
	bounds := source.Bounds()
	flat := image.NewRGBA(bounds)
	draw.Draw(flat, bounds, image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(flat, bounds, source, bounds.Min, draw.Over)
	scaled := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		top, bottom := spanOf(y, height, bounds.Dy())
		for x := range width {
			left, right := spanOf(x, width, bounds.Dx())
			scaled.SetRGBA(x, y, averageOf(flat, bounds.Min.X+left, bounds.Min.Y+top, bounds.Min.X+right, bounds.Min.Y+bottom))
		}
	}
	return scaled
}

func spanOf(index int, target int, source int) (int, int) {
	start := index * source / target
	end := max(start+1, (index+1)*source/target)
	return start, end
}

func averageOf(source *image.RGBA, left int, top int, right int, bottom int) color.RGBA {
	var red, green, blue, count uint64
	for y := top; y < bottom; y++ {
		for x := left; x < right; x++ {
			pixel := source.RGBAAt(x, y)
			red += uint64(pixel.R)
			green += uint64(pixel.G)
			blue += uint64(pixel.B)
			count++
		}
	}
	return color.RGBA{R: uint8(red / count), G: uint8(green / count), B: uint8(blue / count), A: 255}
}

func encodeJPEG(picture image.Image, quality int) ([]byte, error) {
	var buffer bytes.Buffer
	if err := jpeg.Encode(&buffer, picture, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func fitPromptImages(prompt harness.Prompt) harness.Prompt {
	fitted := harness.Prompt{Text: prompt.Text}
	for _, picture := range prompt.Images {
		result := fitImage(picture)
		if result.fits {
			fitted.Images = append(fitted.Images, result.image)
		} else {
			fitted.Text = strings.TrimSpace(fitted.Text + "\n" + result.note)
		}
	}
	return fitted
}

func blindModelNotice(modelName string, count int) string {
	if count == 1 {
		return modelName + " can't see images, so the image wasn't sent."
	}
	return modelName + " can't see images, so the images weren't sent."
}
