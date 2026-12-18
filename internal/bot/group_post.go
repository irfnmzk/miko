package bot

import (
	"errors"
	"fmt"
	"strings"
)

const maxGroupPost = 400

var (
	errPageInGroup      = errors.New("pages do not go in the group: show the page in your task or your own chat, and link the task here")
	errTaskFilesInGroup = errors.New("a task's files stay in the task: post the gist with the task link, without files")
)

func checkGroupPost(text string, files []string) error {
	if strings.Contains(text, "::miko-page{") {
		return errPageInGroup
	}
	if len(files) > 0 && strings.Contains(text, "](task:") {
		return errTaskFilesInGroup
	}
	if length := len([]rune(strings.TrimSpace(text))); length > maxGroupPost {
		return fmt.Errorf("too long for the group (%d characters, at most %d): give the gist in plain words and link the task for the rest", length, maxGroupPost)
	}
	return nil
}
