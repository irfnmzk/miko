package bot

import (
	"fmt"
	"strings"
)

var promptEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")

func letterPrompt(senderName string, text string) string {
	name := promptEscaper.Replace(senderName)
	return fmt.Sprintf("<bot_message from=\"%s\">\n%s\n</bot_message>\n", name, promptEscaper.Replace(text))
}
