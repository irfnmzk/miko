package bot

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	soulFileName  = "SOUL.md"
	soulCharLimit = 2000
)

func (service *Service) soulSection(ctx context.Context, botID string) string {
	soul := strings.TrimSpace(service.readHomeFile(ctx, botID, soulFileName))
	var builder strings.Builder
	fmt.Fprintf(&builder, "Your soul (%s: your voice, character and values; edit it whenever the user shapes your personality or you settle into your role; keep it under %d characters):\n", soulFileName, soulCharLimit)
	if soul == "" {
		builder.WriteString("(not written yet; write it once you know how this user likes to work with you)\n")
		return builder.String()
	}
	if utf8.RuneCountInString(soul) > soulCharLimit {
		builder.WriteString(string([]rune(soul)[:soulCharLimit]) + "\n")
		builder.WriteString("SOUL.md is over the limit and was cut here; shorten it.\n")
		return builder.String()
	}
	builder.WriteString(soul + "\n")
	return builder.String()
}
