package computer

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/irfnmzk/miko/internal/harness"
)

const (
	unixWriteScript = `mkdir -p "$(dirname "$1")" && cat > "$1"`
	unixRunScript   = `mkdir -p "$1" && cd "$1" && exec bash -c "$2"`
)

type agentPC struct {
	runner runner
	system string
	shell  string
}

func (remote agentPC) windows() bool {
	return remote.system == "windows"
}

func (remote agentPC) homeFolder(ctx context.Context) (string, error) {
	arguments := []string{"sh", "-c", `printf %s "$HOME"`}
	if remote.windows() {
		arguments = powerShellArguments(`[Console]::Out.Write($HOME)`)
	}
	output, err := remote.output(ctx, nil, arguments)
	if err != nil {
		return "", err
	}
	home := strings.TrimSpace(string(output))
	if home == "" {
		return "", fmt.Errorf("the pc didn't say where its home folder is")
	}
	return home, nil
}

func (remote agentPC) baseFolder(ctx context.Context) (string, error) {
	if !remote.windows() {
		return remote.homeFolder(ctx)
	}
	output, err := remote.output(ctx, nil, powerShellArguments(`[Console]::Out.Write([Environment]::GetFolderPath('MyDocuments'))`))
	if err != nil {
		return "", err
	}
	documents := strings.TrimSpace(string(output))
	if documents == "" {
		return "", fmt.Errorf("the pc didn't say where its Documents folder is")
	}
	return documents, nil
}

func (remote agentPC) makeFolder(ctx context.Context, folder string) error {
	arguments := []string{"mkdir", "-p", "--", folder}
	if remote.windows() {
		arguments = powerShellArguments(fmt.Sprintf(`[IO.Directory]::CreateDirectory(%s) | Out-Null`, powerShellQuote(folder)))
	}
	_, err := remote.output(ctx, nil, arguments)
	return err
}

func (remote agentPC) exists(ctx context.Context, path string) (bool, error) {
	arguments := []string{"sh", "-c", `if [ -e "$1" ]; then printf yes; else printf no; fi`, "miko-exists", path}
	if remote.windows() {
		arguments = powerShellArguments(fmt.Sprintf(`if (Test-Path -LiteralPath %s) { [Console]::Out.Write('yes') } else { [Console]::Out.Write('no') }`, powerShellQuote(path)))
	}
	output, err := remote.output(ctx, nil, arguments)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(output)) == "yes", nil
}

func (remote agentPC) readFile(ctx context.Context, path string) ([]byte, error) {
	arguments := []string{"cat", "--", path}
	if remote.windows() {
		arguments = powerShellArguments(fmt.Sprintf(`$bytes = [IO.File]::ReadAllBytes(%s); $out = [Console]::OpenStandardOutput(); $out.Write($bytes, 0, $bytes.Length)`, powerShellQuote(path)))
	}
	content, err := remote.output(ctx, nil, arguments)
	if err != nil && missingFileMessage(err.Error()) {
		return nil, harness.ErrFileNotFound
	}
	return content, err
}

func (remote agentPC) writeFile(ctx context.Context, path string, content io.Reader) error {
	arguments := []string{"sh", "-c", unixWriteScript, "miko-write", path}
	if remote.windows() {
		arguments = powerShellArguments(fmt.Sprintf(`$path = %s; [IO.Directory]::CreateDirectory([IO.Path]::GetDirectoryName($path)) | Out-Null; $file = [IO.File]::Create($path); [Console]::OpenStandardInput().CopyTo($file); $file.Close()`, powerShellQuote(path)))
	}
	_, err := remote.output(ctx, content, arguments)
	return err
}

func (remote agentPC) start(ctx context.Context, request pcCommand, output io.Writer) (func() error, error) {
	return remote.runner.start(ctx, nil, remote.runArguments(request), output, func() {})
}

func (remote agentPC) runArguments(request pcCommand) []string {
	if remote.windows() {
		return powerShellCommand(powerShellProgram(remote.shell), windowsRunScript(request))
	}
	arguments := []string{"env"}
	arguments = append(arguments, request.environment...)
	return append(arguments, "bash", "-c", unixRunScript, "miko-run", request.directory, request.line)
}

func windowsRunScript(request pcCommand) string {
	var script strings.Builder
	for _, variable := range request.environment {
		name, value, found := strings.Cut(variable, "=")
		if !found {
			continue
		}
		fmt.Fprintf(&script, "$env:%s = %s; ", name, powerShellQuote(value))
	}
	fmt.Fprintf(&script, "[IO.Directory]::CreateDirectory(%[1]s) | Out-Null; Set-Location -LiteralPath %[1]s; ", powerShellQuote(request.directory))
	script.WriteString(userCommandScript(request.line))
	return script.String()
}

func (remote agentPC) output(ctx context.Context, input io.Reader, arguments []string) ([]byte, error) {
	var output bytes.Buffer
	errorOutput, err := remote.runner.run(ctx, input, &output, arguments)
	if err != nil {
		return output.Bytes(), withMessage(err, strings.TrimSpace(errorOutput))
	}
	return output.Bytes(), nil
}

func powerShellArguments(script string) []string {
	return powerShellCommand(windowsPowerShell, script)
}

func powerShellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func missingFileMessage(message string) bool {
	return strings.Contains(message, "No such file") || strings.Contains(message, "Could not find")
}
