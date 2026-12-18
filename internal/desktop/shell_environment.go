package desktop

import (
	"bytes"
	"strings"
)

const environmentMarker = "__MIKO_ENVIRONMENT__"

var skippedVariables = map[string]bool{"PWD": true, "OLDPWD": true, "SHLVL": true, "_": true, "TERM": true, "PS1": true}

func environmentAfterMarker(output []byte) map[string]string {
	entries := bytes.Split(output, []byte{0})
	variables := map[string]string{}
	started := false
	for _, entry := range entries {
		text := strings.TrimLeft(string(entry), "\r\n")
		if !started {
			started = strings.HasSuffix(text, environmentMarker)
			continue
		}
		name, value, found := strings.Cut(text, "=")
		if !found || name == "" || skippedVariables[name] {
			continue
		}
		variables[name] = value
	}
	return variables
}
