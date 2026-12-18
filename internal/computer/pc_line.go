package computer

import "github.com/irfnmzk/miko/internal/harness"

func (computer *Computer) pcLine(request harness.MachineCommand) string {
	if request.WindowsLine != "" && computer.pcSystem() == "windows" {
		return request.WindowsLine
	}
	return computer.withPCBrowser(request.Line)
}
