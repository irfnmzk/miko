package vault

import (
	"sort"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
)

const (
	minimumScrubLength   = 4
	minimumFileLineScrub = 16
)

type scrubValue struct {
	text  string
	label string
	until int64
}

func (service *Service) remember(botID string, secretName string, field api.SecretField, value string) {
	label := "[secret:" + secretName + "/" + field.Name + "]"
	until := service.options.Now().Add(scrubWindow).Unix()
	kept := []scrubValue{}
	for _, existing := range service.scrubs[botID] {
		if existing.until > service.options.Now().Unix() && existing.label != label {
			kept = append(kept, existing)
		}
	}
	for _, text := range scrubTexts(field, value) {
		kept = append(kept, scrubValue{text: text, label: label, until: until})
	}
	sort.Slice(kept, func(left, right int) bool { return len(kept[left].text) > len(kept[right].text) })
	service.scrubs[botID] = kept
}

func scrubTexts(field api.SecretField, value string) []string {
	texts := []string{}
	if len(value) >= minimumScrubLength {
		texts = append(texts, value)
	}
	if !field.File {
		return texts
	}
	for _, line := range strings.Split(value, "\n") {
		line = strings.TrimSpace(line)
		if len(line) >= minimumFileLineScrub {
			texts = append(texts, line)
		}
	}
	return texts
}

func (service *Service) scrub(botID string, text string) string {
	service.mutex.Lock()
	values := service.scrubs[botID]
	service.mutex.Unlock()
	now := service.options.Now().Unix()
	for _, value := range values {
		if value.until > now {
			text = strings.ReplaceAll(text, value.text, value.label)
		}
	}
	return text
}
