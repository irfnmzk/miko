package computer

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/harness"
)

func TestSecretEnvGoesThroughStdinAndNeverIntoTheDockerExecArguments(t *testing.T) {
	fake := newFakeDocker(t)
	fake.running()

	process, err := fake.computer.Start(context.Background(), harness.MachineCommand{
		Line: "show input", Directory: "/home/user/.miko/bots/abc/home", Secrets: []string{"GH_TOKEN=ghp_very_secret"},
	})
	if err != nil {
		t.Fatalf("start: %v", err)
	}

	if process.ExitCode() != 0 || string(process.Output()) != "GH_TOKEN=ghp_very_secret\n" {
		t.Fatalf("expected the secret on stdin, got %q", process.Output())
	}
	for _, call := range fake.calls() {
		if strings.Contains(call, "ghp_very_secret") {
			t.Fatalf("the secret reached the docker arguments: %s", call)
		}
	}
}

func TestTheSecretsScriptExportsEachVariableBeforeRunningTheCommand(t *testing.T) {
	needsPOSIXShell(t)
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is not installed")
	}
	runID := newRunID()
	t.Cleanup(func() { os.Remove(filepath.Join(runsFolder, runID)) })
	command := exec.Command("bash", "-c", secretsScript, "miko-run", `printf '%s|%s' "$GH_TOKEN" "$NOTE"`, t.TempDir(), runID)
	command.Stdin = secretsInput([]string{"GH_TOKEN=a b'c", "NOTE=line one\nline two"})
	var output bytes.Buffer
	command.Stdout = &output

	if err := command.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	if output.String() != "a b'c|line one\nline two" {
		t.Fatalf("unexpected output %q", output.String())
	}
}

func TestSecretFilesArePackedReadableOnlyByTheirOwner(t *testing.T) {
	archive, err := secretArchive([]SecretFile{{Name: "GOOGLE_APPLICATION_CREDENTIALS", Content: []byte(`{"key":"x"}`)}})
	if err != nil {
		t.Fatalf("pack: %v", err)
	}

	if !bytes.Contains(archive, []byte("GOOGLE_APPLICATION_CREDENTIALS")) || !bytes.Contains(archive, []byte("0000600")) {
		t.Fatalf("expected the file with mode 0600 in the archive")
	}
	if SecretFilePath("abc", "GOOGLE_APPLICATION_CREDENTIALS") != "/dev/shm/miko-secrets/abc/GOOGLE_APPLICATION_CREDENTIALS" {
		t.Fatalf("unexpected path %s", SecretFilePath("abc", "GOOGLE_APPLICATION_CREDENTIALS"))
	}
}
