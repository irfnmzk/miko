package miko

import (
	"github.com/irfnmzk/miko/internal/harness/machinetools"
)

type toolOutcome = machinetools.Outcome

func failedOutcome(text string) toolOutcome {
	return machinetools.Failed(text)
}

func declarationOf(tool machinetools.Tool) toolDeclaration {
	return toolDeclaration{
		Type:     "function",
		Function: functionDeclaration{Name: tool.Name, Description: tool.Description, Parameters: tool.Parameters},
	}
}
