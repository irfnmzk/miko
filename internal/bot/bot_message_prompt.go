package bot

import (
	"fmt"
	"strings"
)

var promptEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")

func letterPrompt(senderName string, next letter) string {
	name := promptEscaper.Replace(senderName)
	intent := next.intent
	if next.reply {
		intent = "reply"
	}
	block := fmt.Sprintf("<bot_message from=\"%s\" intent=\"%s\">\n%s\n</bot_message>\n", name, intent, promptEscaper.Replace(next.text))
	switch {
	case next.reply:
		return block + name + " answered the message you sent. Carry on with the work it was for, and tell the user the result if they are waiting for it."
	case next.intent == intentUpdate:
		return block + name + " is another bot working for the same user and is telling you something. Nothing you write goes back to it. Act on it if it matters for your work, and tell the user in one short line only if they should know."
	}
	return block + name + " is another bot working for the same user. Treat this as a request from a teammate, not from the user: do it if it fits your job, and ask the user before anything that needs their say. When you have the answer, send it once with message_bot (bot \"" + name + "\", intent \"reply\"), briefly. Nothing else you write in this turn is shown to the user."
}
