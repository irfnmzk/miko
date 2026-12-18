package computer

const (
	windowsPowerShell = "powershell.exe"
	powerShellSeven   = "pwsh.exe"
	PowerShellSeven   = "pwsh"
	powerShellPrelude = "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; $OutputEncoding = [System.Text.Encoding]::UTF8; "
)

func powerShellCommand(program string, script string) []string {
	return []string{program, "-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", powerShellPrelude + script}
}

func userCommandScript(line string) string {
	return line + "\nif ($LASTEXITCODE) { exit $LASTEXITCODE }"
}

func powerShellProgram(shell string) string {
	if shell == PowerShellSeven {
		return powerShellSeven
	}
	return windowsPowerShell
}
