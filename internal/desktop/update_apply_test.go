package desktop

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func shellWithUpdate(t *testing.T, update *availableUpdate) (*shell, *[]deviceState) {
	var announced []deviceState
	home := t.TempDir()
	opened := &shell{file: &savedFile{home: home}, update: update, pcs: newPCAgents(home, nil)}
	opened.announce = func(state deviceState) { announced = append(announced, state) }
	return opened, &announced
}

func failingInstaller() *updateInstaller {
	return &updateInstaller{install: installation{system: "linux", arch: "amd64"}}
}

func TestAFailedUpdateShowsTheProblemAndCanBeTriedAgain(t *testing.T) {
	opened, announced := shellWithUpdate(t, &availableUpdate{Version: "v1.4.0", UpdatedBy: updatedByApp})
	restarted := false

	opened.installUpdate(context.Background(), failingInstaller(), func() error { restarted = true; return nil })

	if restarted {
		t.Fatal("restarted after a failed update")
	}
	if opened.update.Progress != "" || opened.update.Problem == "" {
		t.Fatalf("update %+v, want no progress and a problem", opened.update)
	}
	if len(*announced) != 2 || (*announced)[0].Update.Progress != progressUpdating || (*announced)[1].Update.Problem == "" {
		t.Fatalf("announced %+v, want updating and then the problem", *announced)
	}
	if _, started := opened.startUpdating(); !started {
		t.Fatal("a failed update can't be tried again")
	}
}

func TestAnUpdateTheSystemInstallsIsNotStartedByTheApp(t *testing.T) {
	opened, _ := shellWithUpdate(t, &availableUpdate{Version: "v1.4.0", UpdatedBy: updatedBySystem})

	if _, started := opened.startUpdating(); started {
		t.Fatal("started an update the system package manager owns")
	}
}

func TestASecondUpdateRequestWaitsForTheFirst(t *testing.T) {
	opened, _ := shellWithUpdate(t, &availableUpdate{Version: "v1.4.0", UpdatedBy: updatedByApp})

	opened.startUpdating()

	if _, started := opened.startUpdating(); started {
		t.Fatal("started a second update while one runs")
	}
}

func TestAFailedRestartSaysTheUpdateIsInstalled(t *testing.T) {
	setup := []byte("setup program")
	server := releaseServer(t, map[string][]byte{
		"miko-setup-windows-amd64.exe": setup,
		checksumsFile:                  checksums(map[string][]byte{"miko-setup-windows-amd64.exe": setup}),
	})
	installer := &updateInstaller{
		client:   server.Client(),
		folder:   t.TempDir(),
		install:  installation{system: "windows", arch: "amd64", installedBy: installedBySetup},
		runSetup: func(context.Context, string) error { return nil },
	}
	opened, _ := shellWithUpdate(t, &availableUpdate{Version: "v1.4.0", UpdatedBy: updatedByApp, Download: server.URL + "/v1.4.0/miko-setup-windows-amd64.exe"})

	opened.installUpdate(context.Background(), installer, func() error { return errors.New("no such file") })

	want := "miko v1.4.0 is installed. Quit and open miko again to use it."
	if opened.update.Problem != want || opened.update.Progress != "" {
		t.Fatalf("update %+v, want problem %q", opened.update, want)
	}
}

func TestOfferingTheSameReleaseAgainKeepsTheUpdateRunning(t *testing.T) {
	opened, _ := shellWithUpdate(t, &availableUpdate{Version: "v1.4.0", UpdatedBy: updatedByApp})
	opened.startUpdating()

	opened.offerUpdate(availableUpdate{Version: "v1.4.0", UpdatedBy: updatedByApp})

	if opened.update.Progress != progressUpdating {
		t.Fatalf("update %+v, want it still updating", opened.update)
	}
}

func TestTheReplacementWaitsForThisProcessAndKeepsTheOtherFlags(t *testing.T) {
	got := replacementArguments([]string{"--home", "/h", "--after", "12", "--after=3", "--listen", "127.0.0.1:1"}, 99)

	want := []string{"--after", "99", "--home", "/h", "--listen", "127.0.0.1:1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("arguments %v, want %v", got, want)
	}
}
