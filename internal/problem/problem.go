package problem

import "errors"

type Problem struct {
	Message string
	Code    string
}

func (problem *Problem) Error() string {
	return problem.Message
}

func New(message string) error {
	return &Problem{Message: message}
}

func WithCode(code string, message string) error {
	return &Problem{Message: message, Code: code}
}

func Message(err error) (string, bool) {
	var found *Problem
	if errors.As(err, &found) {
		return found.Message, true
	}
	return "", false
}

func Code(err error) string {
	var found *Problem
	if errors.As(err, &found) {
		return found.Code
	}
	return ""
}
