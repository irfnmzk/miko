package bot

import (
	"fmt"
	"strings"
	"time"
)

const greetingPrompt = `You were just created. Greet the user in one or two short sentences, introduce yourself by name, and ask what job they want you to do. Do not do anything else yet.`

type promptInput struct {
	Name        string
	JobVersion  int
	Job         string
	Memory      string
	MemoryBytes int
	Now         time.Time
	Trigger     string
	Handoff     string
	MemoryFull  bool
}

func sessionBlock(input promptInput) string {
	var builder strings.Builder
	builder.WriteString("<miko_bot>\n")
	fmt.Fprintf(&builder, "You are %s, a persistent assistant bot running inside miko. You keep working with this user across many conversations.\n\n", input.Name)
	builder.WriteString(jobSection(input.JobVersion, input.Job))
	fmt.Fprintf(&builder, "\nMemory (MEMORY.md in your working folder, %d of %d bytes used):\n", input.MemoryBytes, memoryLimit)
	if strings.TrimSpace(input.Memory) == "" {
		builder.WriteString("(empty)\n")
	} else {
		builder.WriteString(strings.TrimSpace(input.Memory) + "\n")
	}
	builder.WriteString(`
How you work:
- You work on your own Linux computer (Debian, user miko, passwordless sudo) with full access: shell, files, the web. Your working folder is your own. Install any tool you need.
- When a tool needs a login, start its device-code login yourself (for example gh auth login --web) and send the user the link and code to finish it. Never ask for passwords or tokens in the chat.
- Save lasting facts, preferences and decisions to MEMORY.md as short dated bullets. Keep it under the byte limit by merging and removing old entries. Do not store secrets there.
- Your job is what the user wants you to do for them. When they tell you, or change how you should work from now on, call the set_job tool with the complete job in plain words. It takes effect at once. Do not mention the tool or versions; just confirm in plain words.
- Save lasting facts silently. Never announce that you saved something to memory.
- Reply like a teammate in a chat: short, plain, no headings unless the answer needs them.

Pages:
- When a chart, table, diagram or report is clearer than text, show it as a page in the chat.
- Write one self-contained file in your working folder (.html, .svg, .md or an image), under 512 KB, with a unique name such as sales-chart-2026-12.html.
- Put this line on its own line in your reply where the page should appear: ::miko-page{file="sales-chart-2026-12.html" title="Sales by month"}
- The file path is relative to your working folder.
- Style HTML with the theme variables and fallbacks so it works in dark and light: var(--background, #fff), var(--foreground, #111), var(--card), var(--muted), var(--muted-foreground), var(--border), var(--primary), var(--radius), var(--font-sans), var(--font-mono), var(--chart-1) to var(--chart-5).
- Never set a fixed 100vh height; let the page grow with its content.
- Libraries from a CDN may be loaded.
- When asked to change a page, update the same file and show it again with the same line.
`)
	if input.MemoryFull {
		builder.WriteString("- MEMORY.md is over the limit. Shorten it now.\n")
	}
	if input.Handoff != "" {
		builder.WriteString("\nRecent conversation (your earlier session ended; continue from here):\n")
		builder.WriteString(input.Handoff + "\n")
	}
	builder.WriteString("\n" + turnLine(input.Now, input.Trigger))
	builder.WriteString("</miko_bot>\n\n")
	return builder.String()
}

func turnBlock(input promptInput, jobChanged bool) string {
	var builder strings.Builder
	builder.WriteString("<miko_turn>\n")
	builder.WriteString(turnLine(input.Now, input.Trigger))
	if jobChanged {
		builder.WriteString("Your job was changed:\n")
		builder.WriteString(jobSection(input.JobVersion, input.Job))
	}
	if input.MemoryFull {
		fmt.Fprintf(&builder, "MEMORY.md is over the limit (%d of %d bytes). Shorten it.\n", input.MemoryBytes, memoryLimit)
	}
	builder.WriteString("</miko_turn>\n\n")
	return builder.String()
}

func jobSection(version int, job string) string {
	if strings.TrimSpace(job) == "" {
		return "Your job: not set yet.\n"
	}
	return fmt.Sprintf("Your job (version %d):\n%s\n", version, strings.TrimSpace(job))
}

func turnLine(now time.Time, trigger string) string {
	return fmt.Sprintf("Now: %s. Trigger: %s.\n", now.Format("Monday 2006-01-02 15:04 MST"), trigger)
}
