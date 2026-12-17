package bot

import (
	"fmt"
	"strings"
)

var promptEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")

func letterPrompt(senderName string, next letter) string {
	name := promptEscaper.Replace(senderName)
	block := fmt.Sprintf("<bot_message from=\"%s\">\n%s\n</bot_message>\n", name, promptEscaper.Replace(next.text))
	if next.needsAnswer {
		return block + fmt.Sprintf("%[1]s is another bot working for the same user and needs an answer. Send it with message_bot; %[1]s does not see this chat. Tell your user in one short line what you answered.\n", name)
	}
	return block + fmt.Sprintf("%[1]s is another bot working for the same user and needs no answer: do not message %[1]s back about this. Act on it if it matters for your work, and tell your user in one short line only if they should know.\n", name)
}
