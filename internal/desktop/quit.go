package desktop

import "fmt"

func quitQuestion(workingAgents int) string {
	if workingAgents == 1 {
		return "1 agent is still working. Quitting stops it."
	}
	return fmt.Sprintf("%d agents are still working. Quitting stops them.", workingAgents)
}

func updateQuestion(workingAgents int) string {
	if workingAgents == 1 {
		return "1 agent is still working. Updating restarts miko and stops it."
	}
	return fmt.Sprintf("%d agents are still working. Updating restarts miko and stops them.", workingAgents)
}
