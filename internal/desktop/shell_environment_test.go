package desktop

import "testing"

func TestTheLoginShellsVariablesAreReadAfterItsGreeting(t *testing.T) {
	output := []byte("Welcome back!\n" + environmentMarker + "\x00PATH=/home/me/.nvm/bin:/usr/bin\x00PWD=/tmp\x00GREETING=a=b\x00")
	variables := environmentAfterMarker(output)
	if variables["PATH"] != "/home/me/.nvm/bin:/usr/bin" || variables["GREETING"] != "a=b" {
		t.Fatalf("variables = %v", variables)
	}
	if _, kept := variables["PWD"]; kept {
		t.Fatal("PWD was kept")
	}
}
