package bot

import (
	"fmt"
	"strings"
	"time"
)

const textingReminder = "When you write to the user, text like a helpful teammate: plain and easy to read, with everything they need and what comes next, never only a confirmation.\n"

const greetingPrompt = `You were just created. Greet the user in one or two short sentences, introduce yourself by name, then call ask_user to ask what job they want you to do. ` + jobChoices

const unnamedGreetingPrompt = `You were just created and have no name yet. Greet the user in one or two short sentences, and ask what they want to call you, then call ask_user to ask what job they want you to do. When they give you a name, call set_name with it. ` + jobChoices

const jobChoices = `Offer 2 to 4 example jobs as choices: concrete, useful to anyone and in everyday words, fitted to what you know about the user. They can also write their own. Do no other work before they answer.`

type promptInput struct {
	Name           string
	Home           string
	JobVersion     int
	Job            string
	Soul           string
	Memory         string
	User           string
	Skills         string
	Teammates      string
	Now            time.Time
	Trigger        string
	Handoff        string
	Routines       string
	Watchers       string
	Notes          []string
	Tasks          string
	Connections    string
	Offline        string
	BackOnline     bool
	NoComputer     bool
	OnPC           bool
	InThread       bool
	Storage        string
	StorageWarning bool
	Unsaved        string
	Computer       string
}

func sessionBlock(input promptInput) string {
	var builder strings.Builder
	builder.WriteString("<miko_bot>\n")
	fmt.Fprintf(&builder, "You are %s, one of this user's AI teammates, running in miko. You keep working with them across many conversations, with your own computer, your own task list and other bots beside you.\n\n", input.Name)
	if input.Home != "" {
		fmt.Fprintf(&builder, "Your home folder is %s. It is ~ in your shell and every command starts there. Give file tools this full path, and never write outside it.\n\n", input.Home)
	}
	builder.WriteString(input.Soul)
	builder.WriteString("\n" + jobSection(input.JobVersion, input.Job))
	builder.WriteString(input.User)
	builder.WriteString(input.Memory)
	builder.WriteString(input.Skills)
	builder.WriteString(input.Teammates)
	builder.WriteString(rulesFor(rulesInput{onPC: input.OnPC, inThread: input.InThread}))
	if input.Computer != "" {
		builder.WriteString("\nYour computer: " + input.Computer + "\n")
	}
	if input.Storage != "" {
		builder.WriteString(input.Storage + "\n")
	}
	builder.WriteString(unsavedLine(input.Unsaved))
	builder.WriteString("\nYour connections:\n" + listOrNone(input.Connections))
	builder.WriteString("\nYour routines:\n" + listOrNone(input.Routines))
	builder.WriteString("\nYour watchers:\n" + listOrNone(input.Watchers))
	builder.WriteString("\nYour open tasks:\n" + listOrNone(input.Tasks))
	if input.Handoff != "" {
		builder.WriteString("\nRecent conversation (your earlier session ended; continue from here):\n")
		builder.WriteString(input.Handoff + "\n")
	}
	builder.WriteString("\n" + turnLine(input.Now, input.Trigger))
	builder.WriteString(offlineLine(input.Offline, input.NoComputer))
	builder.WriteString(notesSection(input.Notes))
	builder.WriteString("</miko_bot>\n\n")
	return builder.String()
}

func turnBlock(input promptInput, jobChanged bool) string {
	var builder strings.Builder
	builder.WriteString("<miko_turn>\n")
	builder.WriteString(turnLine(input.Now, input.Trigger))
	builder.WriteString(offlineLine(input.Offline, input.NoComputer))
	if input.BackOnline {
		builder.WriteString(backOnlineLine)
	}
	if input.StorageWarning {
		builder.WriteString(input.Storage + "\n")
	}
	builder.WriteString(unsavedLine(input.Unsaved))
	builder.WriteString(textingReminder)
	if jobChanged {
		builder.WriteString("Your job was changed:\n")
		builder.WriteString(jobSection(input.JobVersion, input.Job))
	}
	builder.WriteString(notesSection(input.Notes))
	builder.WriteString("</miko_turn>\n\n")
	return builder.String()
}

const computerWorksLine = "Your computer works this turn: your shell, files and browser are ready. Never go by an earlier belief that you could not run commands; try first.\n"

const backOnlineLine = "Your computer is back online: your shell, files and browser work again, so try them before saying you can't.\n"

func offlineLine(reason string, noComputer bool) string {
	if noComputer {
		return "You have no computer yet: no shell, files or browser. If this work needs them, ask for one with request_computer.\n"
	}
	if reason == "" {
		return computerWorksLine
	}
	return fmt.Sprintf("Your computer is offline (%s): no shell, files or browser this turn. Use your connections, or tell the user what you could not do.\n", reason)
}

func unsavedLine(unsaved string) string {
	if unsaved == "" {
		return ""
	}
	return unsaved + "\n"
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

func listOrNone(list string) string {
	if strings.TrimSpace(list) == "" {
		return "(none)\n"
	}
	return list
}

func notesSection(notes []string) string {
	if len(notes) == 0 {
		return ""
	}
	return "Since your last turn:\n- " + strings.Join(notes, "\n- ") + "\n"
}
