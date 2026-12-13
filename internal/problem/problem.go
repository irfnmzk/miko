package problem

import "errors"

type Problem struct {
	Message string
}

func (problem *Problem) Error() string {
	return problem.Message
}

func New(message string) error {
	return &Problem{Message: message}
}

func Message(err error) (string, bool) {
	var found *Problem
	if errors.As(err, &found) {
		return found.Message, true
	}
	return "", false
}
