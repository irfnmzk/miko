package group

import (
	"sort"
	"strings"
	"unicode"

	"github.com/irfnmzk/miko/internal/store"
)

type reason string

const (
	reasonMention    reason = "mention"
	reasonEveryone   reason = "everyone"
	reasonFollowUp   reason = "follow-up"
	reasonFirst      reason = "first member"
	reasonBotMention reason = "bot mention"
)

const everyoneMention = "everyone"

type recipient struct {
	bot    store.Bot
	reason reason
}

func route(text string, members []store.Bot, lastSpeakerID string) []recipient {
	mentioned, everyone := mentions(text, members)
	if everyone {
		return withReason(members, reasonEveryone)
	}
	if len(mentioned) > 0 {
		return withReason(mentioned, reasonMention)
	}
	for _, member := range members {
		if member.ID == lastSpeakerID {
			return []recipient{{bot: member, reason: reasonFollowUp}}
		}
	}
	if len(members) == 0 {
		return nil
	}
	return []recipient{{bot: members[0], reason: reasonFirst}}
}

func withReason(members []store.Bot, why reason) []recipient {
	recipients := make([]recipient, 0, len(members))
	for _, member := range members {
		recipients = append(recipients, recipient{bot: member, reason: why})
	}
	return recipients
}

func mentions(text string, members []store.Bot) ([]store.Bot, bool) {
	byLongestName := append([]store.Bot(nil), members...)
	sort.SliceStable(byLongestName, func(left, right int) bool {
		return len([]rune(byLongestName[left].Name)) > len([]rune(byLongestName[right].Name))
	})
	lower := strings.ToLower(text)
	found := map[string]bool{}
	everyone := false
	for index := 0; index < len(lower); index++ {
		if lower[index] != '@' || !startsWord(lower, index) {
			continue
		}
		rest := lower[index+1:]
		if hasName(rest, everyoneMention) && !namedEveryone(members) {
			everyone = true
			continue
		}
		for _, member := range byLongestName {
			if hasName(rest, strings.ToLower(member.Name)) {
				found[member.ID] = true
				break
			}
		}
	}
	mentioned := []store.Bot{}
	for _, member := range members {
		if found[member.ID] {
			mentioned = append(mentioned, member)
		}
	}
	return mentioned, everyone
}

func startsWord(text string, index int) bool {
	if index == 0 {
		return true
	}
	previous := rune(text[index-1])
	return unicode.IsSpace(previous) || strings.ContainsRune("([{\"'", previous)
}

func hasName(text string, name string) bool {
	if name == "" || !strings.HasPrefix(text, name) {
		return false
	}
	if len(text) == len(name) {
		return true
	}
	next := rune(text[len(name)])
	return !unicode.IsLetter(next) && !unicode.IsDigit(next) && next != '_' && next != '-'
}

func namedEveryone(members []store.Bot) bool {
	for _, member := range members {
		if strings.EqualFold(member.Name, everyoneMention) {
			return true
		}
	}
	return false
}
