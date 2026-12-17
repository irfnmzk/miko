package miko

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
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

	fitted := fitImage(original)

	if !fitted.fits || fitted.note != "" || !bytes.Equal(fitted.image.Data, original.Data) {
		t.Fatalf("a small image changed: %+v", fitted.note)
	}
}

func TestALargeImageIsShrunkToTwoThousandPixelsWithANote(t *testing.T) {
	fitted := fitImage(harness.Image{MimeType: "image/png", Data: pngOf(t, 4000, 1000)})

	if !fitted.fits || fitted.image.MimeType != "image/jpeg" || fitted.shown != image.Pt(2000, 500) {
		t.Fatalf("expected a 2000x500 jpeg, got %v %s", fitted.shown, fitted.image.MimeType)
	}
	if fitted.note != "[Image: original 4000x1000, displayed at 2000x500. Multiply coordinates by 2.00 to map to original image.]" {
		t.Fatalf("unexpected note %q", fitted.note)
	}
}

func TestAnUndecodableImageOverTheLimitIsLeftOut(t *testing.T) {
	fitted := fitImage(harness.Image{MimeType: "image/webp", Data: bytes.Repeat([]byte{1}, maxImageBytes+1)})

	if fitted.fits || !strings.Contains(fitted.note, "Image omitted") {
		t.Fatalf("expected the image left out, got %+v", fitted.note)
	}
}

func TestOnlyImagesFromTheLastThreeTurnsAreSent(t *testing.T) {
	picture := harness.Image{MimeType: "image/png", Data: []byte("png")}
	var history []chatMessage
	for turn := 0; turn < 5; turn++ {
		history = append(history, userMessage(harness.Prompt{Text: "look", Images: []harness.Image{picture}}))
		history = append(history, chatMessage{Role: roleAssistant, Content: textContent("seen")})
	}

	encoded, _ := json.Marshal(requestMessages("system", history, outgoingOptions{acceptsImages: true}))

	if strings.Count(string(encoded), `"type":"image_url"`) != 3 || strings.Count(string(encoded), earlierImage) != 2 {
		t.Fatalf("expected 3 images and 2 omitted, got %s", encoded)
	}
}

func TestAttachingAnImageForATextOnlyModelSaysSo(t *testing.T) {
	fixture := newAgentFixture(t, []string{textChunk("ok"), finishChunk("stop")})
	sessionID := fixture.newSession(t)
	picture := harness.Image{MimeType: "image/png", Data: pngOf(t, 10, 10)}

	fixture.agent.Prompt(context.Background(), sessionID, harness.Prompt{Text: "what is this", Images: []harness.Image{picture}})

	notices := fixture.eventsOf(harness.EventNotice)
	if len(notices) != 1 || notices[0].Text != "Qwen Coder can't see images, so the image wasn't sent." {
		t.Fatalf("expected one notice, got %+v", notices)
	}
	if strings.Contains(fixture.endpoint.request(0), `"image_url"`) {
		t.Fatalf("the image was sent to a text-only model")
	}
}

func TestAVisionModelGetsTheImageAndNoNotice(t *testing.T) {
	fixture := newAgentFixture(t, []string{textChunk("a cat"), finishChunk("stop")})
	fixture.store.ReplaceEndpointModels(context.Background(), "open", []store.EndpointModel{{
		ModelID: "qwen/coder", Name: "Qwen Coder", ContextLength: 100000, Tools: true, Pinned: true, Images: true,
	}})
	sessionID := fixture.newSession(t)
	picture := harness.Image{MimeType: "image/png", Data: pngOf(t, 10, 10)}

	fixture.agent.Prompt(context.Background(), sessionID, harness.Prompt{Text: "what is this", Images: []harness.Image{picture}})

	if len(fixture.eventsOf(harness.EventNotice)) != 0 || !strings.Contains(fixture.endpoint.request(0), `"image_url"`) {
		t.Fatalf("the image did not reach the vision model")
	}
}
