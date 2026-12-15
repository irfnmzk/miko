package bot

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"
)

const soulCharLimit = 2000

func (service *Service) soulSection(ctx context.Context, botID string) string {
	soul := strings.TrimSpace(service.identityText(ctx, botID, identitySoul))
	var builder strings.Builder
	fmt.Fprintf(&builder, "Your soul (your voice, character and values; change it with the memory tool, target soul, whenever the user shapes your personality or you settle into your role; keep it under %d characters):\n", soulCharLimit)
	if soul == "" {
		builder.WriteString("(not written yet; write it once you know how this user likes to work with you)\n")
		return builder.String()
	}
	if utf8.RuneCountInString(soul) > soulCharLimit {
		builder.WriteString(string([]rune(soul)[:soulCharLimit]) + "\n")
		builder.WriteString("Your soul is over the limit and was cut here; shorten it.\n")
		return builder.String()
	}
	builder.WriteString(soul + "\n")
	return builder.String()
}
