package fleet

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/agent/home"
	"github.com/irfnmzk/miko/internal/store"
)

const fakeRuntimeVariable = "MIKO_FLEET_FAKE_RUNTIME"

var fixtureDatabase []byte

func TestMain(m *testing.M) {
	if state := os.Getenv(fakeRuntimeVariable); state != "" {
		os.Exit(runFakeRuntime(state, os.Args[1:]))
	}
	folder, err := os.MkdirTemp("", "miko-fleet-fixture-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "create fixture folder:", err)
		os.Exit(1)
	}
	database, err := store.Open(filepath.Join(folder, "miko.db"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "open fixture database:", err)
		os.RemoveAll(folder)
		os.Exit(1)
	}
	database.Close()
	fixtureDatabase, err = os.ReadFile(filepath.Join(folder, "miko.db"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "read fixture database:", err)
		os.RemoveAll(folder)
		os.Exit(1)
	}
	status := m.Run()
	os.RemoveAll(folder)
	os.Exit(status)
}

func runFakeRuntime(state string, arguments []string) int {
	logFakeCall(state, arguments)
	containerFile := filepath.Join(state, fakeContainerName(arguments)+".container")
	goneFile := filepath.Join(state, fakeContainerName(arguments)+".gone")
	switch {
	case len(arguments) >= 2 && arguments[0] == "container" && arguments[1] == "inspect":
		content, err := os.ReadFile(containerFile)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error: No such container")
			return 1
		}
		fmt.Print(string(content))
	case arguments[0] == "run":
		label := arguments[slices.Index(arguments, "--label")+1]
		os.WriteFile(containerFile, []byte("true "+strings.TrimPrefix(label, "miko.spec=")), 0o600)
		os.Remove(goneFile)
	case arguments[0] == "rm":
		os.Remove(containerFile)
	case arguments[0] == "exec" && fileExists(goneFile):
		fmt.Fprintln(os.Stderr, "Error response from daemon: No such container: "+fakeContainerName(arguments))
		return 1
	case arguments[0] == "exec":
		return fakeExec(filepath.Join(state, fakeContainerName(arguments)), arguments)
	}
	return 0
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func fakeContainerName(arguments []string) string {
	if index := slices.Index(arguments, "--name"); index >= 0 {
		return arguments[index+1]
	}
	if arguments[0] != "exec" {
		return arguments[len(arguments)-1]
	}
	for _, argument := range arguments {
		if strings.HasPrefix(argument, "miko-computer-") {
			return argument
		}
	}
	return "unknown"
}

func logFakeCall(state string, arguments []string) {
	file, err := os.OpenFile(filepath.Join(state, "calls"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer file.Close()
	fmt.Fprintln(file, strings.Join(arguments, " "))
}

func boxPath(state string, inside string) string {
	return filepath.Join(state, "box", filepath.FromSlash(inside))
}

func fakeExec(state string, arguments []string) int {
	at := func(marker string) []string {
		index := slices.Index(arguments, marker)
		if index < 0 {
			return nil
		}
		return arguments[index+1:]
	}
	if rest := at("miko-save"); rest != nil {
		root := boxPath(state, rest[0])
		os.MkdirAll(root, 0o755)
		if err := home.Save(root, os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}
	if rest := at("miko-unsaved"); rest != nil {
		if err := home.WriteUnsaved(os.Stdout, boxPath(state, rest[0])); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}
	if rest := at("miko-marker"); rest != nil {
		target := boxPath(state, rest[0])
		if len(rest) == 2 {
			os.MkdirAll(filepath.Dir(target), 0o755)
			os.WriteFile(target, []byte(rest[1]+"\n"), 0o644)
			return 0
		}
		content, _ := os.ReadFile(target)
		os.Stdout.Write(content)
		return 0
	}
	if rest := at("miko-import"); rest != nil {
		return fakeImport(boxPath(state, rest[0]))
	}
	return 0
}

func fakeImport(folder string) int {
	os.RemoveAll(filepath.Join(folder, "home"))
	compressed, err := gzip.NewReader(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	archive := tar.NewReader(compressed)
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			return 0
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		target := filepath.Join(folder, filepath.FromSlash(header.Name))
		os.MkdirAll(filepath.Dir(target), 0o755)
		if header.Typeflag == tar.TypeSymlink {
			os.Symlink(header.Linkname, target)
			continue
		}
		content, _ := io.ReadAll(archive)
		os.WriteFile(target, content, 0o644)
		os.Chtimes(target, header.ModTime, header.ModTime)
	}
}
