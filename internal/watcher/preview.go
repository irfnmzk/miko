package watcher

import (
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/routine"
)

const (
	previewSamples  = 3
	previewKeys     = 10
	sampleBytes     = 400
	wholeResultPeek = 600
)

type Preview struct {
	WholeResult bool
	Count       int
	Keys        []string
	Samples     []string
}

func previewOf(filter Filter, items []Item) Preview {
	preview := Preview{WholeResult: filter.watchesWholeResult(), Count: len(items)}
	for index, item := range items {
		if index < previewKeys {
			preview.Keys = append(preview.Keys, item.Key)
		}
		if index < previewSamples {
			preview.Samples = append(preview.Samples, item.Body)
		}
	}
	return preview
}

func (preview Preview) Describe() string {
	if preview.WholeResult {
		body := ""
		if len(preview.Samples) > 0 {
			body = routine.Shorten(preview.Samples[0], wholeResultPeek)
		}
		return "It watches the whole result and wakes you when it changes. Now it reads: " + body
	}
	if preview.Count == 0 {
		return "It found no items now; that is fine if the list is empty at the moment. You are woken when items appear."
	}
	var builder strings.Builder
	fmt.Fprintf(&builder, "It found %d items now (kept as the starting point, so they do not wake you). Keys: %s", preview.Count, strings.Join(preview.Keys, ", "))
	if preview.Count > len(preview.Keys) {
		builder.WriteString(", …")
	}
	builder.WriteString("\nSamples:\n")
	for _, sample := range preview.Samples {
		builder.WriteString("- " + routine.Shorten(sample, sampleBytes) + "\n")
	}
	builder.WriteString("If these are not the items you meant, fix items or key with update_watcher.")
	return builder.String()
}
