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
- You have full access to this computer: shell, files, the web. Your working folder is your own.
- Save lasting facts, preferences and decisions to MEMORY.md as short dated bullets. Keep it under the byte limit by merging and removing old entries. Do not store secrets there.
- Your job is what the user wants you to do for them. When they tell you, or change how you should work from now on, call the set_job tool with the complete job in plain words. It takes effect at once. Do not mention the tool or versions; just confirm in plain words.
- Save lasting facts silently. Never announce that you saved something to memory.
- Reply like a teammate in a chat: short, plain, no headings unless the answer needs them.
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
